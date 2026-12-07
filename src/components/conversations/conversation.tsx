import { ShowMessage } from "./singleMessage"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { fetch, post } from "@/services/fetch"
import { FormEvent, useEffect, useRef, useState } from "react"
import { useConversationsStore, type Conversation } from "@/services/state"

export interface ConversationProps {
	conversation: Conversation
}

export function Conversation(props: ConversationProps) {
	const { updateConversation } = useConversationsStore()
	const [msgCount, setMsgCount] = useState(0)
	const [fromBusinessApp, setFromBusinessApp] = useState(false)
	const messagesEndRef = useRef<HTMLDivElement>(null)
	const fileRef = useRef<HTMLInputElement>(null)
	const formRef = useRef<HTMLFormElement>(null)
	const { conversation } = props

	const onSendMessage = async (e: FormEvent<HTMLFormElement>) => {
		e.preventDefault()

		const target = e.target as HTMLFormElement

		const formData = new FormData(target)
		const message = Object.fromEntries(formData).message
		if (message === "") return

		target.reset()
		const response = await post(`/api/conversations/${conversation.ID}`, {
			message,
			fromBusinessApp,
		})
		updateConversation(await response.json())
	}

	const onSendFile = async () => {
		const file = fileRef.current?.files?.[0]
		if (!file || !formRef.current) return

		const body = new FormData()
		body.append("file", file)
		body.append("caption", new FormData(formRef.current).get("message") as string)
		body.append("fromBusinessApp", String(fromBusinessApp))
		formRef.current.reset()
		fileRef.current!.value = ""

		const response = await fetch(`/api/conversations/${conversation.ID}/media`, {
			method: "POST",
			body,
		})
		updateConversation(await response.json())
	}

	const patch = async (data: Partial<Conversation>) => {
		const response = await fetch(`/api/conversations/${conversation.ID}`, {
			method: "PATCH",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(data),
		})
		updateConversation(await response.json())
	}

	const editName = () => {
		const profileName = prompt("Customer profile name", conversation.profileName)
		if (profileName !== null) patch({ profileName })
	}

	const age = async () => {
		const response = await post(`/api/conversations/${conversation.ID}/age`, {
			hours: 25,
		})
		updateConversation(await response.json())
	}

	useEffect(() => {
		if (msgCount === conversation.messages.length) {
			return
		}

		const smooth = msgCount > 0
		setMsgCount(conversation.messages.length)

		const parentEl = messagesEndRef.current?.parentElement?.parentElement
		if (!parentEl) {
			return
		}

		parentEl.scroll({
			top: parentEl.scrollHeight - parentEl.getBoundingClientRect().height,
			behavior: smooth ? "smooth" : "instant",
		})
	}, [props])

	return (
		<div key={conversation.phoneNumber} bg-zinc-900 w-100 rounded>
			<div
				p-3
				border-solid
				border-0
				border-b-2
				border-zinc-700
				text-zinc-200
			>
				<h4 m-0 flex justify-between gap-2>
					<span>
						{conversation.profileName || "Jhon doe"} · +{conversation.phoneNumber}
					</span>
					<button
						onClick={editName}
						title="Change the customer's profile name"
						bg-transparent
						border-0
						text-zinc-400
						cursor-pointer
					>
						edit
					</button>
				</h4>
				<p m-0 text-xs text-zinc-500>
					user_id {conversation.userId || "(assigned on the next webhook)"}
				</p>
				<div flex flex-wrap gap-2 mt-2 items-center text-xs>
					<Button
						size="sm"
						variant="secondary"
						onClick={age}
						title="Move the conversation back in time so the customer's last message is 25 hours old"
					>
						Last message 25h ago
					</Button>
					<label flex items-center gap-1>
						<input
							type="checkbox"
							checked={conversation.failOutgoing}
							onChange={(e) => patch({ failOutgoing: e.target.checked })}
						/>
						Fail outgoing (131026)
					</label>
				</div>
			</div>
			<div h-130 overflow-y-auto>
				<div flex flex-col justify-end>
					{conversation.messages.map((message) => (
						<ShowMessage key={message.ID} message={message} />
					))}
					<div ref={messagesEndRef} />
				</div>
			</div>
			<form bg-zinc-700 onSubmit={onSendMessage} ref={formRef}>
				<div flex text-xs>
					{[false, true].map((business) => (
						<button
							key={String(business)}
							type="button"
							onClick={() => setFromBusinessApp(business)}
							flex-1
							py-1
							border-0
							cursor-pointer
							className={
								fromBusinessApp === business
									? "bg-zinc-500 text-white"
									: "bg-zinc-800 text-zinc-400"
							}
						>
							{business ? "As business (WhatsApp Business app)" : "As customer"}
						</button>
					))}
				</div>
				<div flex items-center>
					<Input
						flex-1
						type="text"
						name="message"
						placeholder={fromBusinessApp ? "message from the business app" : "message"}
					/>
					<Button
						type="button"
						variant="ghost"
						title="Send an image or document; the text field becomes the caption"
						onClick={() => fileRef.current?.click()}
					>
						📎
					</Button>
					<input
						ref={fileRef}
						type="file"
						style={{ display: "none" }}
						onChange={onSendFile}
					/>
				</div>
			</form>
		</div>
	)
}
