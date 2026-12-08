import type { Conversation, Message } from "@/services/state"
import { account } from "@/services/account"

export const DEFAULT_PROFILE_NAME = "Jhon doe"

export const profileName = (c: Conversation) =>
	c.profileName || DEFAULT_PROFILE_NAME

export function lastMessage(c: Conversation): Message | undefined {
	return c.messages[c.messages.length - 1]
}

export function lastActivity(c: Conversation) {
	const last = lastMessage(c)
	if (last) return last.timestamp
	return c.CreatedAt ? Math.floor(new Date(c.CreatedAt).getTime() / 1000) : 0
}

const DAY = 24 * 60 * 60

// windowOpen mirrors delivery.WindowOpen on the server.
export function windowOpen(c: Conversation, now = Date.now() / 1000) {
	let last = 0
	for (const m of c.messages) {
		if (m.direction === "out" && m.timestamp > last) last = m.timestamp
	}
	const onboardedAt = account()?.account.onboardedAt
	const since = onboardedAt
		? Math.floor(new Date(onboardedAt).getTime() / 1000)
		: 0
	return last > 0 && last >= since && now - last < DAY
}

export function messagePreview(m: Message) {
	if (m.type === "image") return m.message ? `Photo · ${m.message}` : "Photo"
	if (m.type === "document") return m.filename || "Document"
	return m.message || m.headerMessage || ""
}
