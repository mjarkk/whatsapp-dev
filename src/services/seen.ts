import { createSignal } from "solid-js"
import type { Conversation } from "./state"

const storageKey = "whatsapp-dev-seen"

function read(): Record<number, number> {
	try {
		return JSON.parse(localStorage.getItem(storageKey) ?? "{}")
	} catch {
		return {}
	}
}

// seen is per conversation id the timestamp of the newest message looked at.
const [seen, setSeen] = createSignal(read())

// Conversations never opened in this browser only count messages that arrived after the page loaded.
const loadedAt = Math.floor(Date.now() / 1000)

export function markSeen(conversation: Conversation) {
	const newest = conversation.messages.reduce(
		(max, m) => Math.max(max, m.timestamp),
		0,
	)
	if (seen()[conversation.ID] === newest) return
	const next = { ...seen(), [conversation.ID]: newest }
	setSeen(next)
	localStorage.setItem(storageKey, JSON.stringify(next))
}

// unreadCount counts business messages, the ones the developer did not write in this UI.
export function unreadCount(conversation: Conversation) {
	const since = seen()[conversation.ID] ?? loadedAt
	return conversation.messages.filter(
		(m) => m.direction === "in" && m.timestamp > since,
	).length
}
