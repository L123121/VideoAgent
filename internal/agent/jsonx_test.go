package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/MOLI0711/MOLIVedio/internal/provider"
)

func TestParseResultRepairsCommonModelFormatting(t *testing.T) {
	known := map[string]Evidence{"segment:s1": {ID: "segment:s1", Kind: "transcript", StartMS: 0, EndMS: 1000, Text: "fixture"}}
	raw := "Here is the required result:\n```json\n{\n  \"status\": \"answered\",\n  \"claims\": [{\"text\": \"line one\nline two\", \"evidence_ids\": [\"segment:s1\",],},],\n  \"limitations\": [],\n}\n```\nHope this helps."
	result, err := ParseResult(raw, known)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Claims) != 1 || result.Claims[0].Text != "line one\nline two" || len(result.Evidence) != 1 {
		t.Fatalf("unexpected repaired result: %+v", result)
	}
}

func TestParseResultStillRejectsUnknownEvidenceAfterRepair(t *testing.T) {
	known := map[string]Evidence{"segment:s1": {ID: "segment:s1", Kind: "transcript", StartMS: 0, EndMS: 1000, Text: "fixture"}}
	raw := "```json\n{\"status\":\"answered\",\"claims\":[{\"text\":\"x\",\"evidence_ids\":[\"segment:other\"]}],\"limitations\":[],}\n```"
	if _, err := ParseResult(raw, known); err == nil {
		t.Fatal("repaired output cited evidence that was never read")
	}
}

func TestEngineRepairsFencedFinalAnswer(t *testing.T) {
	content := "Result follows:\n```json\n{\"status\":\"answered\",\"claims\":[{\"text\":\"上传后异步处理。\",\"evidence_ids\":[\"segment:s1\"],},],\"limitations\":[],}\n```"
	engine := Engine{Model: scripted(t, searchCall(), provider.ChatResponse{Content: content}), Search: &testSearch{}, Options: Options{MaxModelCalls: 4, MaxToolCalls: 3, AllowedTools: []string{"search_segments"}}}
	result, err := engine.Run(context.Background(), "上传后呢？", nil, &State{})
	if err != nil || len(result.Claims) != 1 || result.AnswerStatus != "answered" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestEngineDegradesAfterInvalidFinalAnswer(t *testing.T) {
	engine := Engine{Model: scripted(t,
		searchCall(),
		provider.ChatResponse{Content: "not json"},
		provider.ChatResponse{Content: "still not json"},
		provider.ChatResponse{Content: `{"status":"answered"`},
	), Search: &testSearch{}, Options: Options{MaxModelCalls: 6, MaxToolCalls: 3, AllowedTools: []string{"search_segments"}}}
	state := &State{}
	result, err := engine.Run(context.Background(), "上传后呢？", nil, state)
	if err != nil {
		t.Fatal(err)
	}
	if result.AnswerStatus != "insufficient_evidence" || len(result.Claims) != 0 || len(result.Evidence) != 0 || len(result.Limitations) != 1 {
		t.Fatalf("invalid answer was not degraded explicitly: %+v", result)
	}
	if state.ModelCalls != 4 {
		t.Fatalf("expected initial answer plus two repair attempts, got %d model calls", state.ModelCalls)
	}
	if !result.Mock {
		t.Fatal("synthetic provider usage was lost during degradation")
	}
}

func TestBuildMindmapGroupsClaimsByEvidenceTime(t *testing.T) {
	evidence := map[string]Evidence{
		"segment:a": {ID: "segment:a", StartMS: 5000, EndMS: 8000, Text: "a"},
		"segment:b": {ID: "segment:b", StartMS: 65000, EndMS: 70000, Text: "b"},
		"segment:c": {ID: "segment:c", StartMS: 75000, EndMS: 80000, Text: "c"},
	}
	claims := []Claim{
		{Text: "later", EvidenceIDs: []string{"segment:c", "segment:b"}},
		{Text: "first", EvidenceIDs: []string{"segment:a"}},
	}
	root := buildMindmap("Demo video", claims, evidence)
	if root.Text != "Demo video" || len(root.Children) != 2 {
		t.Fatalf("unexpected root: %+v", root)
	}
	if root.Children[0].Text != "0:00–0:08" || len(root.Children[0].Children) != 1 || root.Children[0].Children[0].Text != "first" {
		t.Fatalf("first branch incorrect: %+v", root.Children[0])
	}
	if root.Children[1].Text != "1:00–1:20" || len(root.Children[1].Children) != 1 || root.Children[1].Children[0].Text != "later" {
		t.Fatalf("second branch incorrect: %+v", root.Children[1])
	}
	if got := strings.Join(root.Children[1].Children[0].EvidenceIDs, ","); got != "segment:c,segment:b" {
		t.Fatalf("mindmap lost evidence reference: %s", got)
	}
}
