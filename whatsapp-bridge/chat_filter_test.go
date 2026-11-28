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
	if err := store.db.QueryRow(`SELECT count(*) FROM chats WHERE jid = 'drop@g.us'`).Scan(&chats); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRow(`SELECT count(*) FROM messages WHERE chat_jid = 'drop@g.us'`).Scan(&msgs); err != nil {
		t.Fatal(err)
	}
	if chats != 0 || msgs != 0 {
		t.Fatalf("dropped chat was stored: chats=%d messages=%d", chats, msgs)
	}
	if err := store.db.QueryRow(`SELECT count(*) FROM messages WHERE chat_jid = 'keep@g.us'`).Scan(&msgs); err != nil {
		t.Fatal(err)
	}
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

func withAllowList(t *testing.T, value string) {
	t.Helper()
	prev := allowedChats
	allowedChats = parseAllowedChats(value)
	t.Cleanup(func() { allowedChats = prev })
}

func TestMarkChatReadSkipsExcludedChat(t *testing.T) {
	withAllowList(t, "keep@g.us")
	store := newTestMessageStore(t)
	if err := store.MarkChatRead("drop@g.us", time.Now()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := store.db.QueryRow(`SELECT count(*) FROM chats`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("read marker created %d chat rows for an excluded chat", n)
	}
}

func TestDownloadMediaRefusesExcludedChat(t *testing.T) {
	withAllowList(t, "keep@g.us")
	ok, _, _, path, err := downloadMedia(nil, newTestMessageStore(t), "m1", "drop@g.us")
	if ok || path != "" || err == nil {
		t.Fatalf("download for excluded chat: ok=%v path=%q err=%v", ok, path, err)
	}
}

func TestExcludedChatTimerIsKeptInMemoryOnly(t *testing.T) {
	withAllowList(t, "keep@g.us")
	store := newTestMessageStore(t)
	if err := store.UpdateChatEphemeralSettings("timer@g.us", 86400, 200); err != nil {
		t.Fatal(err)
	}
	_ = store.UpdateChatEphemeralSettings("timer@g.us", 0, 100) // older event must not win
	got, err := store.GetChatEphemeralSettings("timer@g.us")
	if err != nil || got.Expiration != 86400 {
		t.Fatalf("got %+v, %v", got, err)
	}
	var n int
	if err := store.db.QueryRow(`SELECT count(*) FROM chats`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("timer for excluded chat was written to disk (%d rows)", n)
	}
}
