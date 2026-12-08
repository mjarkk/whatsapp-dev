import { createSignal, For, Show } from "solid-js"
import type { Conversation } from "@/services/state"
import { deliveries, type Delivery } from "@/services/webhooks"
import { formatClock } from "@/lib/format"
import { cn } from "@/lib/utils"
import { animateHeight, createEntrance, createPresence } from "@/lib/motion"
import { AttachIcon, ChevronDownIcon } from "../shell/icons"
import { Modal } from "../shell/modal"
import { sendMedia, sendText } from "./actions"

export const deliveriesFor = (phoneNumber: string) =>
	deliveries()
		.filter((d) => d.phoneNumber === phoneNumber)
		.reverse()

const changeValue = (d: Delivery) => d.payload?.entry?.[0]?.changes?.[0]?.value

function snippet(d: Delivery) {
	const value = changeValue(d)
	if (!value) return ""
	const item =
		value.messages?.[0] ?? value.message_echoes?.[0] ?? value.statuses?.[0]
	if (!item) return JSON.stringify(value)
	if (item.status) {
		return JSON.stringify(
			item.errors
				? { status: item.status, errors: item.errors }
				: { status: item.status },
		)
	}
	return JSON.stringify({ [item.type]: item[item.type] })
}

const badge: Record<Delivery["status"], string> = {
	delivered: "bg-teal-100 text-teal-800",
	failed: "bg-red-100 text-red-800",
	held: "bg-amber-100 text-amber-800",
	sending: "bg-stone-200 text-stone-700 anim-pulse",
}

function DeliveryCard(props: { delivery: Delivery; class?: string }) {
	const [open, setOpen] = createSignal(false)
	const d = () => props.delivery
	let pre!: HTMLPreElement
	return (
		<article
			class={cn(
				"rounded-xl bg-white border border-line overflow-hidden",
				props.class,
			)}
		>
			<button
				type="button"
				aria-expanded={open()}
				onClick={() => animateHeight(pre, () => setOpen((v) => !v))}
				class="w-full flex items-center gap-2 px-3 py-2.5 bg-transparent text-left text-stone-900 cursor-pointer hover:bg-panel active:transform-none"
			>
				<span class="font-semibold">{d().kind}</span>
				<span class="font-mono text-xs text-stone-600">
					{formatClock(d().time)}
				</span>
				<span
					title={d().error || undefined}
					class={cn(
						"ml-auto font-mono text-xs px-2 py-0.5 rounded-md transition-colors duration-300",
						badge[d().status],
					)}
				>
					{d().status === "failed" && d().statusCode
						? String(d().statusCode)
						: d().status}
				</span>
				<span
					class={cn(
						"flex text-stone-600 transition-transform duration-200",
						open() && "rotate-180",
					)}
				>
					<ChevronDownIcon size={12} />
				</span>
			</button>
			<Show when={d().error}>
				<p class="m-0 px-3 pb-2 text-xs text-red-800 anim-fade-in">
					{d().error}
				</p>
			</Show>
			<pre
				ref={pre}
				class={cn(
					"m-0 px-3 py-2.5 border-t border-[#f0ebe1] text-xs leading-normal text-stone-700 whitespace-pre-wrap break-all overflow-hidden",
					!open() && "line-clamp-2",
				)}
			>
				{open()
					? JSON.stringify(changeValue(d()) ?? d().payload, null, 2)
					: snippet(d())}
			</pre>
		</article>
	)
}

// An empty phoneNumber lists the webhooks that are not about one customer.
export function DeliveryList(props: { phoneNumber: string }) {
	const enter = createEntrance("anim-rise")
	return (
		<For
			each={deliveriesFor(props.phoneNumber)}
			fallback={
				<p class="m-0 text-stone-600">
					Nothing sent{props.phoneNumber ? " for this customer" : ""} since the
					server started.
				</p>
			}
		>
			{(delivery) => {
				const entrance = enter()
				return <DeliveryCard delivery={delivery} class={entrance} />
			}}
		</For>
	)
}

export function BusinessReply(props: { conversation: Conversation }) {
	const [text, setText] = createSignal("")
	let file!: HTMLInputElement
	const id = () => `business-reply-${props.conversation.ID}`

	const onSubmit = async (e: SubmitEvent) => {
		e.preventDefault()
		if (!text().trim()) return
		await sendText(props.conversation, text(), true)
		setText("")
	}

	const onFile = async () => {
		const picked = file.files?.[0]
		if (!picked) return
		await sendMedia(props.conversation, picked, text(), true)
		setText("")
		file.value = ""
	}

	return (
		<form onSubmit={onSubmit} class="flex flex-col gap-1.5">
			<label for={id()} class="text-[13px] text-stone-600">
				Reply from the WhatsApp Business app
			</label>
			<div class="flex gap-1.5">
				<input
					id={id()}
					value={text()}
					onInput={(e) => setText(e.currentTarget.value)}
					placeholder="Sent as an echo to your app"
					autocomplete="off"
					class="flex-1 min-w-0 h-11 md:h-10 px-3 rounded-lg border border-field bg-white outline-none focus:border-teal-700"
				/>
				<button
					type="button"
					aria-label="Attach image or document from the business"
					title="Attach image or document"
					onClick={() => file.click()}
					class="w-11 md:w-10 h-11 md:h-10 shrink-0 rounded-lg border border-field bg-white text-stone-600 flex items-center justify-center cursor-pointer hover:bg-paper"
				>
					<AttachIcon />
				</button>
				<input ref={file} type="file" class="hidden" onChange={onFile} />
				<button
					type="submit"
					class="h-11 md:h-10 px-3.5 rounded-lg bg-stone-900 text-white font-medium cursor-pointer hover:bg-stone-700"
				>
					Send
				</button>
			</div>
		</form>
	)
}

export function WebhookPanel(props: {
	conversation: Conversation
	webhookURL: string
	class?: string
}) {
	return (
		<section class={cn("flex-col gap-3.5", props.class)}>
			<div>
				<h2 class="m-0 text-xl font-bold">What your app received</h2>
				<p class="m-0 mt-1 text-stone-600 break-all">
					Webhooks to {props.webhookURL || "your webhook"}, newest first.
				</p>
			</div>
			<BusinessReply conversation={props.conversation} />
			<div class="flex flex-col gap-2.5">
				<DeliveryList phoneNumber={props.conversation.phoneNumber} />
			</div>
		</section>
	)
}

// WebhookStrip is the phone sized way into the webhook log, as a bottom sheet.
export function WebhookStrip(props: {
	conversation: Conversation
	class?: string
}) {
	const [open, setOpen] = createSignal(false)
	const mounted = createPresence(open)
	const list = () => deliveriesFor(props.conversation.phoneNumber)
	const dot = () => {
		const status = list()[0]?.status
		if (!status) return "bg-stone-400"
		return status === "failed"
			? "bg-red-700"
			: status === "held"
				? "bg-amber-500"
				: "bg-teal-700"
	}

	return (
		<>
			<button
				type="button"
				onClick={() => setOpen(true)}
				class={cn(
					"items-center gap-2 h-11 px-3.5 border-b border-line bg-panel text-stone-900 text-[13px] text-left cursor-pointer shrink-0 active:bg-selected active:transform-none",
					props.class,
				)}
			>
				<span
					class={cn(
						"w-2 h-2 rounded-full shrink-0 transition-colors duration-300",
						dot(),
					)}
				/>
				<span class="flex-1 truncate">
					{list()[0]
						? `${list().length} webhook${list().length === 1 ? "" : "s"} · last: ${list()[0].kind} (${list()[0].status})`
						: "No webhooks sent yet · reply as the business"}
				</span>
				<ChevronDownIcon size={14} />
			</button>
			<Modal
				open={open()}
				onClose={() => setOpen(false)}
				title="What your app received"
				sheet
			>
				{/* Only while open: the dialog stays in the DOM, and wider screens show the log beside the phone. */}
				<Show when={mounted()}>
					<div class="flex flex-col gap-2.5">
						<BusinessReply conversation={props.conversation} />
						<DeliveryList phoneNumber={props.conversation.phoneNumber} />
					</div>
				</Show>
			</Modal>
		</>
	)
}
