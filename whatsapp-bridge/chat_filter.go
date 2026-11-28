package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// allowedChats holds the JIDs from WHATSAPP_ALLOWED_CHATS (comma-separated).
// nil means the variable is unset and every chat is stored, as before.
var allowedChats = parseAllowedChats(os.Getenv("WHATSAPP_ALLOWED_CHATS"))

func init() {
	// A set-but-empty value is almost always a typo; failing loudly beats silently storing every chat.
	if v, ok := os.LookupEnv("WHATSAPP_ALLOWED_CHATS"); ok && parseAllowedChats(v) == nil {
		fmt.Fprintln(os.Stderr, "WHATSAPP_ALLOWED_CHATS is set but lists no chat JIDs; unset it to store every chat")
		os.Exit(1)
	}
}

func parseAllowedChats(value string) map[string]struct{} {
	var set map[string]struct{}
	for jid := range strings.SplitSeq(value, ",") {
		if jid = strings.TrimSpace(jid); jid != "" {
			if set == nil {
				set = map[string]struct{}{}
			}
			set[jid] = struct{}{}
		}
	}
	return set
}

// chatAllowed reports whether data for this chat may be stored. Store methods
// silently skip other chats, so live messages, history sync, calls and chat
// metadata from them never reach disk.
func chatAllowed(jid string) bool {
	if allowedChats == nil {
		return true
	}
	_, ok := allowedChats[jid]
	return ok
}

// excludedEphemeral keeps disappearing-message timers for chats that are not
// stored, in memory only, so messages sent to them still carry the timer.
var excludedEphemeral sync.Map // jid -> ChatEphemeralSettings

func rememberExcludedEphemeral(jid string, s ChatEphemeralSettings) {
	if prev, ok := excludedEphemeral.Load(jid); ok && prev.(ChatEphemeralSettings).SettingTimestamp > s.SettingTimestamp {
		return
	}
	excludedEphemeral.Store(jid, s)
}

func excludedEphemeralSettings(jid string) (ChatEphemeralSettings, bool) {
	v, ok := excludedEphemeral.Load(jid)
	if !ok {
		return ChatEphemeralSettings{}, false
	}
	return v.(ChatEphemeralSettings), true
}
