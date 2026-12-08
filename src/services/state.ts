import { createStore, reconcile } from "solid-js/store"
import { DBModel } from "@/lib/types"
import { fetch } from "./fetch"

export interface State {
	graphToken: string
	appSecret: string
	phoneNumber: string
	phoneNumberID: string
	webhookURL: string
	webhookVerifyToken: string
	appID: string
	wabaID: string
	businessID: string
	displayName: string
}

export interface Conversation extends DBModel {
	phoneNumberId: string
	phoneNumber: string
	profileName: string
	userId: string
	failOutgoing: boolean
	messages: Array<Message>
}

export interface Message extends DBModel {
	conversationId: number
	whatsappID: string
	// Seen from the customer's phone: "in" was sent by the business.
	direction: "in" | "out"
	type: "" | "text" | "image" | "document" | "template" | "button"
	source: "" | "business_app"
	status: "" | "accepted" | "sent" | "delivered" | "read" | "failed"
	statusError: string | null
	footerMessage: string
	message: string
	headerMessage: string
	timestamp: number
	mediaId: string | null
	mediaLink: string | null
	mimeType: string | null
	filename: string | null
	buttons: null | Array<MessageButton>
}

export interface MessageButton extends DBModel {
	text: string
	payload: string
}

const [info, setInfo] = createStore<State>({
	graphToken: "",
	appSecret: "",
	phoneNumber: "",
	phoneNumberID: "",
	webhookURL: "",
	webhookVerifyToken: "",
	appID: "",
	wabaID: "",
	businessID: "",
	displayName: "",
})

export { info }

export async function loadInfo() {
	const response = await fetch("/api/info")
	setInfo(await response.json())
}

const [store, setStore] = createStore<{ conversations: Array<Conversation> }>({
	conversations: [],
})

export const conversations = () => store.conversations

export async function reloadConversations() {
	const response = await fetch("/api/conversations")
	const list: Array<Conversation> = await response.json()
	setStore("conversations", reconcile(list, { key: "ID" }))
}

export function upsertConversation(conversation: Conversation) {
	const idx = store.conversations.findIndex((c) => c.ID === conversation.ID)
	if (idx === -1) {
		setStore("conversations", (list) => [...list, conversation])
	} else {
		setStore("conversations", idx, reconcile(conversation, { key: "ID" }))
	}
}

export function removeConversation(id: number) {
	setStore("conversations", (list) => list.filter((c) => c.ID !== id))
}

export function addMessage(message: Message) {
	const idx = store.conversations.findIndex(
		(c) => c.ID === message.conversationId,
	)
	if (idx === -1) {
		// A template to a new number starts a conversation the UI has not seen yet.
		reloadConversations()
		return
	}

	const existing = store.conversations[idx].messages.findIndex(
		(m) => m.ID === message.ID,
	)
	if (existing === -1) {
		setStore("conversations", idx, "messages", (messages) => [
			...messages,
			message,
		])
	} else {
		setStore("conversations", idx, "messages", existing, (m) => ({
			...m,
			...message,
		}))
	}
}
