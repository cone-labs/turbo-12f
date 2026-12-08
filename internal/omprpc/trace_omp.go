package omprpc

import (
	"fmt"
	"strings"
	"time"
)

// msgKey names the message a frame belongs to: omp's messageId, else the count of messages started so far.
func (s *session) msgKey(f frame) string {
	if id, _ := f["messageId"].(string); id != "" {
		return id
	}
	return fmt.Sprintf("m%d", s.messageSeq)
}

// traceMessageUpdate times a thinking block from its start to its end and records it when it ends.
func (s *session) traceMessageUpdate(f frame) {
	event, _ := f["assistantMessageEvent"].(map[string]any)
	kind, _ := event["type"].(string)
	if kind != "thinking_start" && kind != "thinking_end" {
		return
	}
	key := s.msgKey(f) + ":" + Show(event["contentIndex"])
	now := s.wp.Clock.Now()
	if kind == "thinking_start" {
		if s.thinkingSince == nil {
			s.thinkingSince = map[string]time.Time{}
		}
		s.thinkingSince[key] = now
		s.trace.ThoughtStart(key)
		return
	}
	if s.thoughtDone[key] {
		return
	}
	s.markThought(key)
	took := 0
	if since, ok := s.thinkingSince[key]; ok {
		took = Seconds(now.Sub(since))
	}
	text, _ := event["content"].(string)
	s.trace.ThoughtEnd(key, took, text)
}

// traceMessageEnd keeps the thinking of a finished reply that no thinking_end frame already gave.
func (s *session) traceMessageEnd(f frame) {
	message, _ := f["message"].(map[string]any)
	if message["role"] != "assistant" {
		return
	}
	blocks, _ := message["content"].([]any)
	for i, b := range blocks {
		block, _ := b.(map[string]any)
		if block["type"] != "thinking" {
			continue
		}
		key := fmt.Sprintf("%s:%d", s.msgKey(f), i)
		if text, _ := block["thinking"].(string); !s.thoughtDone[key] {
			s.markThought(key)
			s.trace.ThoughtEnd(key, 0, text)
		}
	}
}

func (s *session) markThought(key string) {
	if s.thoughtDone == nil {
		s.thoughtDone = map[string]bool{}
	}
	s.thoughtDone[key] = true
}

func (s *session) isHostTool(name string) bool {
	for _, tool := range s.hostTools {
		if tool["name"] == name {
			return true
		}
	}
	return false
}

func (s *session) traceToolStart(f frame) {
	name, _ := f["toolName"].(string)
	title, _ := f["intent"].(string)
	if strings.TrimSpace(title) == "" {
		title = name
	}
	command := ""
	if args, ok := f["args"].(map[string]any); ok && !s.isHostTool(name) {
		command = CommandOf(name, args)
	}
	s.trace.ToolStart(Show(f["toolCallId"]), title, command)
}

func (s *session) traceToolEnd(f frame) {
	name, _ := f["toolName"].(string)
	failed, _ := f["isError"].(bool)
	s.trace.ToolEnd(Show(f["toolCallId"]), name, ResultText(f["result"]), failed)
}

// ResultText is the text a tool answered with: the text parts of its result, joined.
func ResultText(result any) string {
	object, _ := result.(map[string]any)
	parts, _ := object["content"].([]any)
	var texts []string
	for _, p := range parts {
		part, _ := p.(map[string]any)
		if text, _ := part["text"].(string); text != "" {
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, "\n")
}
