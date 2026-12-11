package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAgentProfileRoomMembershipAndConversationSnapshot(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "agents.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project := ProjectRecord{ID: "room-one", Name: "Kabin", RepoDir: t.TempDir(), Pinned: true}
	if err := st.UpsertProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	item, err := st.SaveAgentProfile(ctx, project.ID, AgentProfile{
		Name: " An ", Role: "Biên tập", CLIID: "agy", Instructions: "Soát câu ngắn.", Color: "violet",
	}, true)
	if err != nil || item.Profile.ID == "" || item.Profile.Name != "An" || !item.Assigned {
		t.Fatalf("saved profile = %+v, %v", item, err)
	}
	chat := ConversationRecord{
		ID: "chat", ProjectID: project.ID, Title: "Bản nháp", Mode: "single", CLIIDsJSON: `["agy"]`,
		CapabilityPreset: "ask_all", Status: "active", AgentProfile: &item.Profile,
	}
	if err := st.CreateChatTurn(ctx, &chat, RunRecord{ID: "turn", ConversationID: chat.ID}, nil); err != nil {
		t.Fatal(err)
	}
	other, err := st.ListAgentProfiles(ctx, "")
	if err != nil || len(other) != 1 || other[0].Assigned {
		t.Fatalf("shared office should have the profile without its other room assignment: %+v, %v", other, err)
	}
	edit := item.Profile
	edit.Name = "An Trần"
	edit.Instructions = "Nêu ba góp ý."
	if _, err := st.SaveAgentProfile(ctx, "", edit, true); err != nil {
		t.Fatal(err)
	}
	if err := st.SetOfficeAgent(ctx, project.ID, edit.ID, false); err != nil {
		t.Fatal(err)
	}
	first, err := st.ListAgentProfiles(ctx, project.ID)
	if err != nil || len(first) != 1 || first[0].Assigned || first[0].Profile.Instructions != edit.Instructions {
		t.Fatalf("profile should remain available after leaving one room: %+v, %v", first, err)
	}
	other, err = st.ListAgentProfiles(ctx, "")
	if err != nil || len(other) != 1 || !other[0].Assigned {
		t.Fatalf("membership in another room should be preserved: %+v, %v", other, err)
	}
	reopened, err := st.GetConversation(ctx, chat.ID)
	if err != nil || reopened.AgentProfile == nil || *reopened.AgentProfile != item.Profile {
		t.Fatalf("existing chat should retain its profile snapshot: %+v, %v", reopened.AgentProfile, err)
	}
}
