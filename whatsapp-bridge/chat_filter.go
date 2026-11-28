package main

import (
	"os"
	"strings"
)

// allowedChats holds the JIDs from WHATSAPP_ALLOWED_CHATS (comma-separated).
// nil means the variable is unset and every chat is stored, as before.
var allowedChats = parseAllowedChats(os.Getenv("WHATSAPP_ALLOWED_CHATS"))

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
