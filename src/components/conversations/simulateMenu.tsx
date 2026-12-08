import { createEffect, createSignal, onCleanup, Show } from "solid-js"
import type { Conversation } from "@/services/state"
import { navigate } from "@/services/route"
import { profileName, windowOpen } from "@/lib/conversation"
import { cn } from "@/lib/utils"
import { createPresence } from "@/lib/motion"
import { ChevronDownIcon } from "../shell/icons"
import { Switch } from "../shell/nav"
import {
	deleteConversation,
	expireServiceWindow,
	updateConversation,
} from "./actions"

const itemBase =
	"w-full text-left px-2.5 py-2 rounded-md bg-transparent text-stone-900 flex cursor-pointer hover:bg-paper active:transform-none disabled:cursor-default disabled:opacity-60 disabled:hover:bg-transparent"
const item = cn(itemBase, "flex-col gap-0.5")

const moves: Record<string, (at: number, count: number) => number> = {
	ArrowDown: (at, count) => (at + 1) % count,
	ArrowUp: (at, count) => (at - 1 + count) % count,
	Home: () => 0,
	End: (_, count) => count - 1,
}

export function SimulateMenu(props: { conversation: Conversation }) {
	const [open, setOpen] = createSignal(false)
	const mounted = createPresence(open, 120)
	let root!: HTMLDivElement
	let trigger!: HTMLButtonElement

	createEffect(() => {
		if (!open()) return
		const onDown = (e: MouseEvent) =>
			!root.contains(e.target as Node) && setOpen(false)
		document.addEventListener("mousedown", onDown)
		onCleanup(() => document.removeEventListener("mousedown", onDown))
	})

	const close = () => {
		setOpen(false)
		trigger.focus()
	}

	const items = () => [
		...root.querySelectorAll<HTMLElement>("[role^=menuitem]:not(:disabled)"),
	]

	// Keyboard handling of the WAI-ARIA menu button pattern.
	const onMenuKey = (e: KeyboardEvent) => {
		const move = moves[e.key]
		if (move) {
			e.preventDefault()
			const list = items()
			const at = list.indexOf(document.activeElement as HTMLElement)
			list[move(at, list.length)]?.focus()
		} else if (e.key === "Escape") {
			e.preventDefault()
			close()
		} else if (e.key === "Tab") {
			setOpen(false)
		}
	}

	const run = (action: () => Promise<unknown>) => async () => {
		close()
		await action()
	}

	const editName = run(async () => {
		const name = prompt(
			"Customer profile name",
			profileName(props.conversation),
		)
		if (name !== null)
			await updateConversation(props.conversation, { profileName: name })
	})

	const remove = run(async () => {
		if (
			!confirm(
				`Delete the conversation with ${profileName(props.conversation)}?`,
			)
		)
			return
		await deleteConversation(props.conversation)
		navigate("chats")
	})

	return (
		<div ref={root} class="relative shrink-0">
			<button
				ref={trigger}
				type="button"
				aria-haspopup="menu"
				aria-expanded={open()}
				onClick={() => setOpen((v) => !v)}
				onKeyDown={(e) => {
					if (e.key !== "ArrowDown" || open()) return
					e.preventDefault()
					setOpen(true)
				}}
				class="flex items-center gap-1 h-9 md:h-7 px-3 md:px-2.5 rounded-full bg-white/20 text-white text-xs cursor-pointer hover:bg-white/30"
			>
				Simulate
				<span
					class={cn(
						"flex transition-transform duration-200",
						open() && "rotate-180",
					)}
				>
					<ChevronDownIcon size={12} />
				</span>
			</button>
			<Show when={mounted()}>
				<div
					role="menu"
					ref={() => queueMicrotask(() => items()[0]?.focus())}
					onKeyDown={onMenuKey}
					class={cn(
						"absolute right-0 top-[calc(100%+8px)] z-20 w-72 p-1.5 rounded-xl border border-line bg-white shadow-xl flex flex-col origin-top-right",
						open() ? "anim-menu-in" : "anim-menu-out pointer-events-none",
					)}
				>
					<button type="button" role="menuitem" class={item} onClick={editName}>
						Edit profile name
						<span class="text-xs text-stone-600">
							Now “{profileName(props.conversation)}”
						</span>
					</button>
					<button
						type="button"
						role="menuitem"
						class={item}
						disabled={!windowOpen(props.conversation)}
						onClick={run(() => expireServiceWindow(props.conversation))}
					>
						Close the 24h service window
						<span class="text-xs text-stone-600">
							{windowOpen(props.conversation)
								? "Moves the customer's last message to 25 hours ago"
								: "Closed: the business can only send templates"}
						</span>
					</button>
					<div class="h-px bg-line my-1" />
					<button
						type="button"
						role="menuitemcheckbox"
						aria-checked={props.conversation.failOutgoing}
						class={cn(itemBase, "items-center gap-3")}
						onClick={run(() =>
							updateConversation(props.conversation, {
								failOutgoing: !props.conversation.failOutgoing,
							}),
						)}
					>
						<span class="flex-1 flex flex-col gap-0.5">
							Fail outgoing messages
							<span class="text-xs text-stone-600">
								Business messages fail with error 131026
							</span>
						</span>
						<Switch on={props.conversation.failOutgoing} />
					</button>
					<div class="h-px bg-line my-1" />
					<button type="button" role="menuitem" class={item} onClick={remove}>
						<span class="text-red-800">Delete conversation</span>
						<span class="text-xs text-stone-600">
							Removes it and its messages from whatsapp-dev
						</span>
					</button>
				</div>
			</Show>
		</div>
	)
}
