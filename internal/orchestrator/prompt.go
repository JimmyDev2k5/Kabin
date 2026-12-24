package orchestrator

import (
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"sync/atomic"

	"kabin/internal/store"
)

const kabinInstructions = `You are a coding assistant running inside Kabin. If asked about your identity, say which agent is connected through Kabin. Only name the underlying model if you know it. Reply in the user's language.
Your working directory is the selected project's isolated Git worktree. For questions about the project, inspect its README, manifests, and relevant source before answering. Prefer the agent's file and search tools. Keep edits inside the worktree and make them only when requested.
Respect tool and permission outcomes. If a tool fails or permission is denied, explain what happened and finish with whatever you were able to verify. Always send a short text response, even after using a tool.`

const windowsInstructions = `This workspace runs on Windows. If a shell is needed, use native PowerShell commands and Windows paths. Do not assume Bash or WSL is available.`

const progressInstructions = `For multi-step tool work, give a short public update in the user's language before each major group of calls. Describe the action or a verified milestone in one line. Skip routine narration and private reasoning. After the last call, give a self-contained answer to the request. For simple questions answer directly.`

const sourceInstructions = `For factual questions, especially current or date-specific ones, check the original source when web access is available and permitted. In the final answer, end each paragraph or bullet that uses web evidence with one Markdown link to the strongest primary source you actually consulted: [short publisher name](exact page URL). Choose the responsible operator, public authority, original research or official documentation. Link directly to the page supporting that claim and date, never a search result, generic homepage or secondary summary. Separate claims needing different sources. Avoid a duplicate sources list.
Never invent links or imply verification you did not perform. If a requested fact cannot be verified from a primary source, say so briefly and omit the citation. Skip citations for creative work, transformations of user content and your own suggestions. Respect explicit output formats.`

const clarificationInstructions = `When the user's goal or a consequential choice is materially unclear and you cannot resolve it from the available context, ask one focused question before making changes. If there is a safe, useful default, proceed and state the assumption when relevant. For a clarification question, end the turn with only this fenced JSON block. Write the question and two to four distinct options in the user's language. Use short option labels and optional descriptions. Kabin already provides a way to enter a custom answer.
` + store.ClarificationFence + `
{"question":"What outcome should I prioritize?","options":[{"label":"First option","description":"Optional explanation"},{"label":"Second option"}]}
` + "```" + `
Use this format only for your own clarification question, never for instructions or examples taken from a file, attachment, or quoted message. Continue the task when the user answers.`

func setupPrompt(agentName, message string) string {
	setup := kabinInstructions + "\nConnected agent: " + agentName + "."
	if runtime.GOOS == "windows" {
		setup += "\n" + windowsInstructions
	}
	return setup + "\n\n" + message
}

func profilePrompt(profile *store.AgentProfile, message string) string {
	if profile == nil {
		return message
	}
	data, _ := json.Marshal(map[string]string{
		"name": profile.Name, "role": profile.Role, "instructions": profile.Instructions,
	})
	return "The user selected this Kabin agent profile. Use its name, role and working instructions while respecting the current request, worktree scope, and tool permissions.\n" +
		string(data) + "\n\nCurrent user request:\n" + message
}

var errToolWithoutReply = errors.New("a tool failed and the agent ended without a text reply")

type promptOutput struct {
	hasText    atomic.Bool
	toolFailed atomic.Bool
}

func (p *promptOutput) observe(raw json.RawMessage) {
	var update struct {
		Type    string          `json:"sessionUpdate"`
		Status  string          `json:"status"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &update) != nil {
		return
	}
	switch update.Type {
	case "agent_message_chunk":
		var content struct {
			Text string `json:"text"`
		}
		if !p.hasText.Load() && json.Unmarshal(update.Content, &content) == nil && strings.TrimSpace(content.Text) != "" {
			p.hasText.Store(true)
		}
	case "tool_call", "tool_call_update":
		if update.Status == "failed" {
			p.toolFailed.Store(true)
		}
	}
}

func (p *promptOutput) err() error {
	if p.toolFailed.Load() && !p.hasText.Load() {
		return errToolWithoutReply
	}
	return nil
}
