import { createEffect, For, Match, on, Show, Switch } from "solid-js"
import { getUrl } from "@/services/fetch"
import type { Message } from "@/services/state"
import { formatClock, formatDay } from "@/lib/format"
import { cn } from "@/lib/utils"
import { createEntrance, reducedMotion } from "@/lib/motion"
import { DocumentIcon } from "../shell/icons"
import { quickReply } from "./actions"

function mediaSrc(message: Message) {
	return message.mediaId
		? getUrl(`/api/media/${message.mediaId}`)
		: message.mediaLink ?? undefined
}

function Media(props: { message: Message }) {
	return (
		<Switch>
			<Match when={props.message.type === "image"}>
				<a
					href={mediaSrc(props.message)}
					target="_blank"
					class="block -mx-1 -mt-0.5 mb-1"
				>
					<img
						src={mediaSrc(props.message)}
						alt={props.message.message || "Image"}
						class="block max-w-full max-h-60 rounded-md"
					/>
				</a>
			</Match>
			<Match when={props.message.type === "document"}>
				<a
					href={mediaSrc(props.message)}
					target="_blank"
					class="flex items-center gap-2.5 p-2 mb-1 rounded-lg bg-black/5 text-stone-900 no-underline"
				>
					<DocumentIcon size={20} />
					<span class="truncate">
						{props.message.filename || mediaSrc(props.message) || "document"}
					</span>
				</a>
			</Match>
		</Switch>
	)
}

// Seen from the customer's phone: "out" is what the customer wrote, so it sits on the right.
export function ShowMessage(props: {
	message: Message
	interactive?: boolean
	class?: string
}) {
	const mine = () => props.message.direction === "out"
	const failed = () => props.message.status === "failed"

	return (
		<div
			class={cn("flex flex-col gap-1", mine() ? "items-end" : "items-start")}
		>
			<div
				class={cn(
					"max-w-[85%] md:max-w-[260px] rounded-[10px] overflow-hidden",
					mine()
						? "bg-bubble origin-bottom-right"
						: "bg-white origin-bottom-left",
					props.class,
				)}
			>
				<div class="px-2.5 py-1.5">
					<Show when={props.message.source === "business_app"}>
						<div class="text-[11px] font-semibold text-stone-600 mb-0.5">
							Sent from the Business app
						</div>
					</Show>
					<Media message={props.message} />
					<Show when={props.message.headerMessage}>
						<div class="font-semibold">
							<Formatted text={props.message.headerMessage} />
						</div>
					</Show>
					<Show when={props.message.message}>
						<div class="leading-snug break-words">
							<For each={props.message.message.trim().split("\n")}>
								{(line, index) => (
									<>
										<Show when={index() > 0}>
											<br />
										</Show>
										<Formatted text={line.trim()} />
									</>
								)}
							</For>
						</div>
					</Show>
					<Show when={props.message.footerMessage}>
						<div class="text-[11px] text-stone-600 mt-0.5">
							<Formatted text={props.message.footerMessage} />
						</div>
					</Show>
					<div class="text-[10px] text-stone-600 text-right mt-0.5">
						{formatClock(props.message.timestamp)}
						<Show when={!mine() && props.message.status}>
							<span
								class={cn(
									"ml-1 transition-colors",
									failed() && "text-red-700 font-semibold",
								)}
							>
								· {props.message.status}
							</span>
						</Show>
					</div>
					<Show when={failed() && props.message.statusError}>
						<div class="text-[11px] text-red-700 mt-0.5">
							{props.message.statusError}
						</div>
					</Show>
				</div>
				<For each={props.message.buttons ?? []}>
					{(btn) => (
						<button
							type="button"
							disabled={props.interactive === false}
							onClick={() => quickReply(props.message.conversationId, btn.ID)}
							class="block w-full h-8.5 border-t border-[#ede7dd] bg-white text-teal-700 font-medium cursor-pointer hover:bg-paper active:transform-none disabled:cursor-default disabled:hover:bg-white"
						>
							{btn.text}
						</button>
					)}
				</For>
			</div>
		</div>
	)
}

export function MessageList(props: {
	messages: Array<Message>
	interactive?: boolean
}) {
	let list!: HTMLDivElement
	let rendered = 0
	const enter = createEntrance("anim-bubble")

	createEffect(
		on(
			() => props.messages.length,
			(count) => {
				// scrollIntoView would also scroll the page around the phone.
				list.scrollTo({
					top: list.scrollHeight,
					behavior: rendered > 0 && !reducedMotion() ? "smooth" : "instant",
				})
				rendered = count
			},
		),
	)

	const startsDay = (index: number) =>
		index === 0 ||
		formatDay(props.messages[index - 1].timestamp) !==
			formatDay(props.messages[index].timestamp)

	return (
		<div
			ref={list}
			class="flex-1 min-h-0 overflow-y-auto px-3 py-3.5 flex flex-col gap-2"
		>
			<Show when={props.messages.length === 0}>
				<p class="m-auto text-center text-[13px] text-stone-600">
					No messages yet.
				</p>
			</Show>
			<For each={props.messages}>
				{(message, index) => {
					const entrance = enter()
					return (
						<>
							<Show when={startsDay(index())}>
								<div
									class={cn(
										"self-center text-[11px] px-2.5 py-0.5 rounded-lg bg-amber-100 text-stone-600",
										entrance && "anim-fade-in",
									)}
								>
									{formatDay(message.timestamp)}
								</div>
							</Show>
							<ShowMessage
								message={message}
								interactive={props.interactive}
								class={entrance}
							/>
						</>
					)
				}}
			</For>
		</div>
	)
}

function isSpace(c: string): boolean {
	return c === " " || c === "\n"
}

function formattedParts(text: string) {
	const parts = [{ bold: false, italic: false, text: "" }]
	for (let idx = 0; idx < text.length; idx++) {
		const c = text[idx]
		const part = parts[parts.length - 1]
		if (c == "_") {
			if (part.italic) {
				const prevC = text[idx - 1]
				if (!isSpace(prevC) && prevC !== "_") {
					parts.push({ ...part, italic: false, text: "" })
					continue
				}
			} else {
				const nextC = text[idx + 1]
				if (!isSpace(nextC) && nextC !== "_") {
					parts.push({ ...part, italic: true, text: "" })
					continue
				}
			}
		} else if (c == "*") {
			if (part.bold) {
				const prevC = text[idx - 1]
				if (!isSpace(prevC) && prevC !== "*") {
					parts.push({ ...part, bold: false, text: "" })
					continue
				}
			} else {
				const nextC = text[idx + 1]
				if (!isSpace(nextC) && nextC !== "*") {
					parts.push({ ...part, bold: true, text: "" })
					continue
				}
			}
		}
		part.text += c
	}

	const lastPart = parts[parts.length - 1]
	if (lastPart.italic) {
		lastPart.italic = false
		lastPart.text = "_" + lastPart.text
	}
	if (lastPart.bold) {
		lastPart.bold = false
		lastPart.text = "*" + lastPart.text
	}
	return parts
}

function Formatted(props: { text: string }) {
	return (
		<For each={formattedParts(props.text)}>
			{(el) => (
				<span
					style={{
						"font-weight": el.bold ? 600 : 400,
						"font-style": el.italic ? "italic" : "normal",
					}}
				>
					{el.text}
				</span>
			)}
		</For>
	)
}
