import { fetch, post } from "@/services/fetch"
import { upsertConversation, type Conversation } from "@/services/state"

async function apply(response: Response): Promise<Conversation> {
	const conversation: Conversation = await response.json()
	upsertConversation(conversation)
	return conversation
}

export async function startConversation(
	phoneNumber: string,
	profileName: string,
	message = "Hello world!",
) {
	return apply(
		await post("/api/conversations", { phoneNumber, profileName, message }),
	)
}

export async function sendText(
	conversation: Conversation,
	message: string,
	fromBusinessApp: boolean,
) {
	return apply(
		await post(`/api/conversations/${conversation.ID}`, {
			message,
			fromBusinessApp,
		}),
	)
}

export async function sendMedia(
	conversation: Conversation,
	file: File,
	caption: string,
	fromBusinessApp: boolean,
) {
	const body = new FormData()
	body.append("file", file)
	body.append("caption", caption)
	body.append("fromBusinessApp", String(fromBusinessApp))
	return apply(
		await fetch(`/api/conversations/${conversation.ID}/media`, {
			method: "POST",
			body,
		}),
	)
}

export async function updateConversation(
	conversation: Conversation,
	data: { profileName?: string; failOutgoing?: boolean },
) {
	return apply(
		await fetch(`/api/conversations/${conversation.ID}`, {
			method: "PATCH",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(data),
		}),
	)
}

export async function expireServiceWindow(conversation: Conversation) {
	return apply(
		await post(`/api/conversations/${conversation.ID}/age`, { hours: 25 }),
	)
}

export async function quickReply(conversationId: number, buttonId: number) {
	return apply(
		await post(
			`/api/conversations/${conversationId}/btnQuickReply/${buttonId}`,
			{},
		),
	)
}
