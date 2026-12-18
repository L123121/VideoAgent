package agent

import (
	"fmt"
	"sort"
	"strings"
)

// MindmapNode is a deterministic outline derived from grounded summary claims.
// It never introduces new facts: every node points at the same evidence IDs as
// the claims it was built from.
type MindmapNode struct {
	Text        string        `json:"text"`
	EvidenceIDs []string      `json:"evidence_ids,omitempty"`
	Children    []MindmapNode `json:"children,omitempty"`
}

// buildMindmap groups claims by their earliest evidence timestamp into 60s
// branches (when the video spans more than one window) and keeps the claims as
// leaf nodes. Input order is normalized by timestamp for stable output.
func buildMindmap(title string, claims []Claim, evidence map[string]Evidence) *MindmapNode {
	rootText := strings.TrimSpace(title)
	if rootText == "" {
		rootText = "视频内容导图"
	}
	root := &MindmapNode{Text: rootText}
	if len(claims) == 0 {
		return root
	}
	type rankedClaim struct {
		claim Claim
		start int64
		end   int64
	}
	items := make([]rankedClaim, 0, len(claims))
	for _, claim := range claims {
		start, end := int64(-1), int64(-1)
		for _, id := range claim.EvidenceIDs {
			ev, ok := evidence[id]
			if !ok {
				continue
			}
			if start < 0 || ev.StartMS < start {
				start = ev.StartMS
			}
			if ev.EndMS > end {
				end = ev.EndMS
			}
		}
		if start < 0 {
			start = 0
		}
		if end < start {
			end = start
		}
		items = append(items, rankedClaim{claim: claim, start: start, end: end})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].start < items[j].start })
	type bucket struct {
		key    int64
		end    int64
		claims []Claim
	}
	buckets := map[int64]*bucket{}
	order := []int64{}
	for _, item := range items {
		key := item.start / 60000
		b := buckets[key]
		if b == nil {
			b = &bucket{key: key, end: item.end}
			buckets[key] = b
			order = append(order, key)
		}
		if item.end > b.end {
			b.end = item.end
		}
		b.claims = append(b.claims, item.claim)
	}
	if len(order) <= 1 {
		for _, item := range items {
			root.Children = append(root.Children, MindmapNode{Text: item.claim.Text, EvidenceIDs: append([]string(nil), item.claim.EvidenceIDs...)})
		}
		return root
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	for _, key := range order {
		b := buckets[key]
		branch := MindmapNode{Text: fmt.Sprintf("%s–%s", clockMS(key*60000), clockMS(b.end))}
		for _, claim := range b.claims {
			branch.Children = append(branch.Children, MindmapNode{Text: claim.Text, EvidenceIDs: append([]string(nil), claim.EvidenceIDs...)})
		}
		root.Children = append(root.Children, branch)
	}
	return root
}

func clockMS(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	seconds := ms / 1000
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
