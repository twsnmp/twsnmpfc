package notify

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/twsnmp/twsnmpfc/datastore"
)

func TestFilterAndSortLogsForLLM(t *testing.T) {
	now := time.Now().UnixNano()
	logs := []*datastore.EventLogEnt{}

	// low level logs 60件 (古い順に作成)
	for i := 0; i < 60; i++ {
		logs = append(logs, &datastore.EventLogEnt{
			Level:    "low",
			Time:     now - int64(100-i)*int64(time.Minute),
			Type:     "ping",
			NodeName: fmt.Sprintf("node-low-%d", i),
			Event:    "down",
		})
	}

	// high level logs 60件 (古い順に作成)
	for i := 0; i < 60; i++ {
		logs = append(logs, &datastore.EventLogEnt{
			Level:    "high",
			Time:     now - int64(100-i)*int64(time.Minute),
			Type:     "snmp",
			NodeName: fmt.Sprintf("node-high-%d", i),
			Event:    "critical error",
		})
	}

	res := filterAndSortLogsForLLM(logs)

	// 最大100件に制限されること
	if len(res) != 100 {
		t.Fatalf("expected 100 logs, got %d", len(res))
	}

	// 最初の60件はすべて high であること（最新のhighが先頭）
	for i := 0; i < 60; i++ {
		if !strings.HasPrefix(res[i], "high,") {
			t.Errorf("expected res[%d] to start with high, got %s", i, res[i])
		}
	}
	// 先頭は一番新しい high (i=59)
	if !strings.Contains(res[0], "node-high-59") {
		t.Errorf("expected newest high log first, got %s", res[0])
	}

	// 60件目以降は low であること（残り40件、計100件）
	for i := 60; i < 100; i++ {
		if !strings.HasPrefix(res[i], "low,") {
			t.Errorf("expected res[%d] to start with low, got %s", i, res[i])
		}
	}
	// 60件目は最新の low (i=59)
	if !strings.Contains(res[60], "node-low-59") {
		t.Errorf("expected newest low log at index 60, got %s", res[60])
	}
}

func TestFormatLLMResponse(t *testing.T) {
	// 1. 正常系
	ctx := context.Background()
	resp := &llms.ContentResponse{
		Choices: []*llms.ContentChoice{
			{Content: "  正常な要約テキスト  \n"},
		},
	}
	s := formatLLMResponse(ctx, resp, nil)
	if s != "正常な要約テキスト" {
		t.Errorf("unexpected summary: %s", s)
	}

	// 2. 空欄のレスポンス（Choices[0].Content が空）
	respEmpty := &llms.ContentResponse{
		Choices: []*llms.ContentChoice{
			{Content: "   \n\t "},
		},
	}
	s = formatLLMResponse(ctx, respEmpty, nil)
	if s != "AIから回答がありませんでした。" {
		t.Errorf("unexpected empty response handling: %s", s)
	}

	// 3. Choicesが0件
	respNoChoices := &llms.ContentResponse{
		Choices: []*llms.ContentChoice{},
	}
	s = formatLLMResponse(ctx, respNoChoices, nil)
	if s != "AIから回答がありませんでした。" {
		t.Errorf("unexpected no choices handling: %s", s)
	}

	// 4. コンテキストタイムアウト (context.DeadlineExceeded) で err != nil
	ctxTimeout, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	s = formatLLMResponse(ctxTimeout, nil, context.DeadlineExceeded)
	if !strings.Contains(s, "AIへの問い合わせがタイムアウトしました。") {
		t.Errorf("expected timeout message, got: %s", s)
	}

	// 5. err に deadline exceeded 文字列が含まれる
	s = formatLLMResponse(ctx, nil, errors.New("request deadline exceeded"))
	if !strings.Contains(s, "AIへの問い合わせがタイムアウトしました。") {
		t.Errorf("expected timeout message for string pattern, got: %s", s)
	}

	// 6. ctx がタイムアウトしているが err == nil かつ resp の Content が空（Ollamaで発生するケース）
	s = formatLLMResponse(ctxTimeout, respEmpty, nil)
	if !strings.Contains(s, "AIへの問い合わせがタイムアウトしました。") {
		t.Errorf("expected timeout message when ctx.Err() is DeadlineExceeded, got: %s", s)
	}

	// 7. 通常のエラー
	s = formatLLMResponse(ctx, nil, errors.New("connection refused"))
	if !strings.Contains(s, "AIへの問い合わせがエラーになりました。") {
		t.Errorf("expected error message, got: %s", s)
	}
}
