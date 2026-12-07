package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

type PromptChoice struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

type PromptSelector struct {
	Current string         `json:"current"`
	Choices []PromptChoice `json:"choices"`
}

type PromptOptions struct {
	Model  *PromptSelector `json:"model,omitempty"`
	Effort *PromptSelector `json:"effort,omitempty"`
	Images bool            `json:"images"`
}

type PromptSelection struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

type sessionConfigOption struct {
	ID       string          `json:"id"`
	Category string          `json:"category"`
	Type     string          `json:"type"`
	Current  json.RawMessage `json:"currentValue"`
	Options  []struct {
		PromptChoice
		Group []PromptChoice `json:"options"`
	} `json:"options"`
}

type sessionModels struct {
	Current   string `json:"currentModelId"`
	Available []struct {
		ID   string `json:"modelId"`
		Name string `json:"name"`
	} `json:"availableModels"`
}

func (c *Client) updateConfig(raw json.RawMessage) {
	if !bytes.Contains(raw, []byte(`"config_option_update"`)) {
		return
	}
	var update struct {
		Type    string                `json:"sessionUpdate"`
		Options []sessionConfigOption `json:"configOptions"`
	}
	if json.Unmarshal(raw, &update) == nil && update.Type == "config_option_update" && update.Options != nil {
		c.configMu.Lock()
		c.config.ConfigOptions = update.Options
		c.configMu.Unlock()
	}
}

func (c *Client) selector(kind string) (string, *PromptSelector) {
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	for _, option := range c.config.ConfigOptions {
		if option.Type != "select" || option.ID == "" || !matchesPromptOption(option, kind) {
			continue
		}
		var current string
		if json.Unmarshal(option.Current, &current) != nil {
			continue
		}
		var choices []PromptChoice
		for _, item := range option.Options {
			if item.Value != "" {
				choices = append(choices, item.PromptChoice)
			}
			choices = append(choices, item.Group...)
		}
		if len(choices) > 0 {
			return option.ID, &PromptSelector{Current: current, Choices: choices}
		}
	}
	if kind == "model" && len(c.config.Models.Available) > 0 {
		choices := make([]PromptChoice, 0, len(c.config.Models.Available))
		for _, model := range c.config.Models.Available {
			choices = append(choices, PromptChoice{Value: model.ID, Name: model.Name})
		}
		return "", &PromptSelector{Current: c.config.Models.Current, Choices: choices}
	}
	return "", nil
}

func matchesPromptOption(option sessionConfigOption, kind string) bool {
	if kind == "model" {
		return option.Category == "model" || option.ID == "model"
	}
	return option.Category == "thought_level" || slices.Contains([]string{"thought_level", "reasoning_effort", "effort"}, option.ID)
}

func (c *Client) PromptOptions() PromptOptions {
	_, model := c.selector("model")
	_, effort := c.selector("effort")
	return PromptOptions{Model: model, Effort: effort, Images: c.images}
}

func (c *Client) ConfigurePrompt(ctx context.Context, sessionID string, selection PromptSelection) error {
	for _, choice := range []struct{ kind, value string }{{"model", selection.Model}, {"effort", selection.Effort}} {
		if choice.value == "" {
			continue
		}
		id, selector := c.selector(choice.kind)
		if selector == nil || !slices.ContainsFunc(selector.Choices, func(item PromptChoice) bool { return item.Value == choice.value }) {
			return fmt.Errorf("selected %s is no longer available", choice.kind)
		}
		if selector.Current == choice.value {
			continue
		}
		if id == "" {
			if err := c.Call(ctx, "session/set_model", map[string]string{"sessionId": sessionID, "modelId": choice.value}, nil); err != nil {
				return err
			}
			c.configMu.Lock()
			c.config.Models.Current = choice.value
			c.configMu.Unlock()
			continue
		}
		var result struct {
			Options []sessionConfigOption `json:"configOptions"`
		}
		if err := c.Call(ctx, "session/set_config_option", map[string]string{"sessionId": sessionID, "configId": id, "value": choice.value}, &result); err != nil {
			return err
		}
		if result.Options != nil {
			c.configMu.Lock()
			c.config.ConfigOptions = result.Options
			c.configMu.Unlock()
		}
		_, selected := c.selector(choice.kind)
		if selected == nil || selected.Current != choice.value {
			return fmt.Errorf("agent did not apply selected %s", choice.kind)
		}
	}
	return nil
}
