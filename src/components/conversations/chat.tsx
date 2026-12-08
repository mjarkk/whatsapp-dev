import { createEffect, createSignal, on, Show, type JSX } from "solid-js"
import { info, type Conversation } from "@/services/state"
import { href } from "@/services/route"
import { markSeen } from "@/services/seen"
import { displayNumber } from "@/lib/format"
import { profileName } from "@/lib/conversation"
import { BusinessAvatar, PhoneFrame, PhoneHeader } from "../shell/phone"
import {
	AttachIcon,
	ChevronLeftIcon,
	ChevronRightIcon,
	SendIcon,
} from "../shell/icons"
import { MessageList } from "./singleMessage"
import { SimulateMenu } from "./simulateMenu"
import { WebhookPanel, WebhookStrip } from "./webhooks"
import { sendMedia, sendText } from "./actions"

export function ChatView(props: {
	conversation: Conversation
	prevHref?: string
	nextHref?: string
}) {
	createEffect(
		on(
			() => props.conversation.messages.length,
			() => markSeen(props.conversation),
		),
	)

	return (
		<div class="vt-detail flex-1 min-w-0 h-full overflow-y-auto">
			<div class="h-full md:h-auto md:min-h-full box-border flex flex-col xl:flex-row md:items-center xl:items-start xl:justify-center gap-6 md:p-6">
				<div class="h-full md:h-auto flex flex-col items-center gap-3.5 md:shrink-0">
					<div class="hidden md:flex items-center gap-2.5 max-w-[360px]">
						<StepLink to={props.prevHref} label="Previous conversation">
							<ChevronLeftIcon size={14} />
						</StepLink>
						<p class="m-0 text-[13px] text-stone-600 text-center truncate">
							You are{" "}
							<strong class="text-stone-900">
								{profileName(props.conversation)}
							</strong>{" "}
							· {displayNumber(props.conversation.phoneNumber)}
						</p>
						<StepLink to={props.nextHref} label="Next conversation">
							<ChevronRightIcon size={14} />
						</StepLink>
					</div>
					<PhoneFrame>
						<ChatScreen conversation={props.conversation} />
					</PhoneFrame>
				</div>
				<WebhookPanel
					conversation={props.conversation}
					webhookURL={info.webhookURL}
					class="hidden md:flex w-full max-w-[560px] xl:max-w-[440px] xl:pt-9"
				/>
			</div>
		</div>
	)
}

function StepLink(props: {
	to?: string
	label: string
	children: JSX.Element
}) {
	const base =
		"w-8 h-8 shrink-0 rounded-full border border-field bg-white text-stone-900 flex items-center justify-center hover:bg-selected active:scale-90"
	return (
		<Show
			when={props.to}
			fallback={
				<span aria-hidden="true" class={base + " opacity-40"}>
					{props.children}
				</span>
			}
		>
			<a
				href={props.to}
				aria-label={props.label}
				title={props.label}
				class={base}
			>
				{props.children}
			</a>
		</Show>
	)
}

function ChatScreen(props: { conversation: Conversation }) {
	return (
		<>
			<PhoneHeader
				leading={
					<a
						href={href("chats")}
						aria-label="All conversations"
						class="md:hidden -ml-2 w-11 h-11 shrink-0 flex items-center justify-center text-white"
					>
						<ChevronLeftIcon size={20} />
					</a>
				}
				avatar={<BusinessAvatar class="hidden md:flex" />}
				title={
					<>
						<span class="md:hidden">{profileName(props.conversation)}</span>
						<span class="hidden md:inline">
							{info.displayName || "WhatsApp Dev"}
						</span>
					</>
				}
				subtitle={
					<>
						<span class="md:hidden font-mono">
							{displayNumber(props.conversation.phoneNumber)}
						</span>
						<span class="hidden md:inline">Business account</span>
					</>
				}
				trailing={<SimulateMenu conversation={props.conversation} />}
			/>
			<WebhookStrip conversation={props.conversation} class="flex md:hidden" />
			<MessageList messages={props.conversation.messages} />
			<Composer conversation={props.conversation} />
		</>
	)
}

function Composer(props: { conversation: Conversation }) {
	const [text, setText] = createSignal("")
	let file!: HTMLInputElement
	const id = () => `message-${props.conversation.ID}`

	const onSubmit = async (e: SubmitEvent) => {
		e.preventDefault()
		if (!text().trim()) return
		await sendText(props.conversation, text(), false)
		setText("")
	}

	const onFile = async () => {
		const picked = file.files?.[0]
		if (!picked) return
		await sendMedia(props.conversation, picked, text(), false)
		setText("")
		file.value = ""
	}

	return (
		<form
			onSubmit={onSubmit}
			class="flex items-center gap-1.5 px-2.5 pt-2 pb-4 shrink-0"
		>
			<label for={id()} class="sr-only">
				Message as the customer
			</label>
			<input
				id={id()}
				value={text()}
				onInput={(e) => setText(e.currentTarget.value)}
				placeholder="Message"
				autocomplete="off"
				class="flex-1 min-w-0 h-11 md:h-10 px-4 rounded-full bg-white outline-none focus:ring-2 focus:ring-teal-700/40"
			/>
			<button
				type="button"
				aria-label="Attach image or document"
				title="Attach image or document; the text becomes the caption"
				onClick={() => file.click()}
				class="w-11 md:w-10 h-11 md:h-10 shrink-0 rounded-full bg-transparent text-stone-600 flex items-center justify-center cursor-pointer hover:bg-black/5"
			>
				<AttachIcon />
			</button>
			<input ref={file} type="file" class="hidden" onChange={onFile} />
			<button
				type="submit"
				aria-label="Send"
				class="w-11 md:w-10 h-11 md:h-10 shrink-0 rounded-full bg-teal-700 text-white flex items-center justify-center cursor-pointer hover:bg-teal-800"
			>
				<SendIcon />
			</button>
		</form>
	)
}
