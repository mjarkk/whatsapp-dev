import { DBModel } from "@/lib/types"
import { create } from "zustand"
import { fetch } from "./fetch"

export interface State {
	graphToken: string
	appSecret: string
	phoneNumber: string
	phoneNumberID: string
	webhookURL: string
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

interface ConversationsState {
	conversations: Array<Conversation>
	setConversations: (conversations: Array<Conversation>) => void
	newConversation: (conversation: Conversation) => void
	updateConversation: (conversation: Conversation) => void
	addMessage: (message: Message) => void
	reload: () => Promise<void>
}

export const useConversationsStore = create<ConversationsState>((set) => ({
	conversations: [],
	setConversations(conversations) {
		set((state) => ({ ...state, conversations }))
	},
	newConversation(conversation) {
		set((state) => {
			for (let idx = 0; idx < state.conversations.length; idx++) {
				const conversationNeedle = state.conversations[idx]

				if (conversation.phoneNumberId === conversationNeedle.phoneNumberId) {
					const conversations = [...state.conversations]
					conversations[idx] = conversation
					return {
						...state,
						conversations,
					}
				}
			}

			return {
				...state,
				conversations: [...state.conversations, conversation],
			}
		})
	},
	updateConversation(conversation) {
		set((state) => {
			const conversations = [...state.conversations]
			for (let idx = 0; idx < conversations.length; idx++) {
				if (conversations[idx].ID === conversation.ID) {
					conversations[idx] = conversation
					break
				}
			}

			return {
				...state,
				conversations,
			}
		})
	},
	async reload() {
		const response = await fetch("/api/conversations")
		const conversations = await response.json()
		set((state) => ({ ...state, conversations }))
	},
	addMessage(message) {
		const known = useConversationsStore
			.getState()
			.conversations.some((c) => c.ID === message.conversationId)
		if (!known) {
			// A template to a new number starts a conversation the UI has not seen yet.
			useConversationsStore.getState().reload()
			return
		}

		set((state) => {
			const idx = state.conversations.findIndex(
				(conversation) => conversation.ID === message.conversationId,
			)
			if (idx === -1) return state

			const conversation = state.conversations[idx]
			const messages = [...conversation.messages]
			const existing = messages.findIndex((m) => m.ID === message.ID)
			if (existing === -1) {
				messages.push(message)
			} else {
				messages[existing] = { ...messages[existing], ...message }
			}

			const conversations = [...state.conversations]
			conversations[idx] = { ...conversation, messages }
			return { ...state, conversations }
		})
	},
}))
