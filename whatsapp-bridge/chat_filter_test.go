package main

import (
	"testing"
	"time"
)

func TestParseAllowedChats(t *testing.T) {
	if parseAllowedChats("") != nil || parseAllowedChats(" , ") != nil {
		t.Fatal("empty value must mean no filter")
	}
	set := parseAllowedChats(" 1@g.us ,2@s.whatsapp.net,")
	if len(set) != 2 {
		t.Fatalf("got %v", set)
	}
}

func TestStoreSkipsChatsOutsideAllowList(t *testing.T) {
	prev := allowedChats
	allowedChats = parseAllowedChats("keep@g.us")
	t.Cleanup(func() { allowedChats = prev })

	store := newTestMessageStore(t)
	now := time.Now()
	for _, jid := range []string{"keep@g.us", "drop@g.us"} {
		if err := store.StoreChat(jid, "n", now); err != nil {
			t.Fatal(err)
		}
		if err := store.StoreMessage("id-"+jid, jid, "1", "hi", now, false, "", "", "", nil, nil, nil, 0, ""); err != nil {
			t.Fatal(err)
		}
	}

	var chats, msgs int
	_ = store.db.QueryRow(`SELECT count(*) FROM chats WHERE jid = 'drop@g.us'`).Scan(&chats)
	_ = store.db.QueryRow(`SELECT count(*) FROM messages WHERE chat_jid = 'drop@g.us'`).Scan(&msgs)
	if chats != 0 || msgs != 0 {
		t.Fatalf("dropped chat was stored: chats=%d messages=%d", chats, msgs)
	}
	_ = store.db.QueryRow(`SELECT count(*) FROM messages WHERE chat_jid = 'keep@g.us'`).Scan(&msgs)
	if msgs != 1 {
		t.Fatalf("allowed chat message missing: %d", msgs)
	}
}

func TestNoAllowListStoresEverything(t *testing.T) {
	prev := allowedChats
	allowedChats = nil
	t.Cleanup(func() { allowedChats = prev })
	if !chatAllowed("any@g.us") {
		t.Fatal("unset allow-list must allow every chat")
	}
}
