import {
	createEffect,
	createMemo,
	createSignal,
	onCleanup,
	onMount,
	Show,
} from "solid-js"
import { conversations } from "@/services/state"
import { href, navigate, replaceRoute, wide } from "@/services/route"
import { unreadCount } from "@/services/seen"
import { digitsOnly, displayNumber } from "@/lib/format"
import { lastActivity, profileName, windowOpen } from "@/lib/conversation"
import { randomPhoneNumber, randomProfileName } from "@/lib/random"
import type { Conversation } from "@/services/state"
import { ConversationList, type ChatFilter } from "./list"
import { ChatView } from "./chat"
import { startConversation, type ConversationDraft } from "./actions"
import { NewConversation } from "./newConversation"

const filters: Record<ChatFilter, (c: Conversation) => boolean> = {
	all: () => true,
	unread: (c) => unreadCount(c) > 0,
	open: (c) => windowOpen(c),
	failing: (c) => c.failOutgoing,
}

export function Chats(props: { selectedId?: number }) {
	const [filter, setFilter] = createSignal<ChatFilter>("all")
	const [query, setQuery] = createSignal("")
	const [draft, setDraft] = createSignal<ConversationDraft>()
	let search!: HTMLInputElement

	const all = createMemo(() =>
		[...conversations()].sort((a, b) => lastActivity(b) - lastActivity(a)),
	)

	const counts = createMemo(() => {
		const result = {} as Record<ChatFilter, number>
		for (const key of Object.keys(filters) as Array<ChatFilter>)
			result[key] = all().filter(filters[key]).length
		return result
	})

	const items = createMemo(() => {
		const q = query().trim().toLowerCase()
		const qDigits = digitsOnly(q)
		return all().filter(
			(c) =>
				filters[filter()](c) &&
				(!q ||
					profileName(c).toLowerCase().includes(q) ||
					(qDigits.length > 0 && c.phoneNumber.includes(qDigits))),
		)
	})

	const startNumber = () => {
		const digits = digitsOnly(query())
		return digits.length >= 6 &&
			!conversations().some((c) => c.phoneNumber === digits)
			? displayNumber(digits)
			: undefined
	}

	const current = createMemo(() =>
		conversations().find((c) => c.ID === props.selectedId),
	)

	// Tablet and desktop always show a chat; on a phone the list is the home screen. The first chat
	// goes into the URL, so a reorder or filter does not swap the open chat (and mark the next one seen).
	createEffect(() => {
		const first = items()[0]
		if (wide() && !current() && first) replaceRoute("chats", first.ID)
	})

	const stepHref = (delta: number) => {
		const id = current()?.ID
		const position = items().findIndex((c) => c.ID === id)
		const target = items()[position + delta]
		return position !== -1 && target ? href("chats", target.ID) : undefined
	}

	const compose = (phoneNumber = randomPhoneNumber()) =>
		setDraft({
			phoneNumber,
			profileName: randomProfileName(),
			message: "Hello world!",
		})

	const start = async (draft: ConversationDraft) => {
		const conversation = await startConversation(draft)
		setDraft(undefined)
		setQuery("")
		setFilter("all")
		navigate("chats", conversation.ID)
	}

	onMount(() => {
		const onKey = (e: KeyboardEvent) => {
			if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
				e.preventDefault()
				search.focus()
				search.select()
				return
			}
			if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return
			if (e.defaultPrevented) return
			if (
				(e.target as HTMLElement).closest(
					"input, textarea, select, [contenteditable], [role=menu], dialog",
				)
			)
				return
			const target = stepHref(e.key === "ArrowDown" ? 1 : -1)
			if (target) {
				e.preventDefault()
				location.hash = target
			}
		}
		window.addEventListener("keydown", onKey)
		onCleanup(() => window.removeEventListener("keydown", onKey))
	})

	return (
		<>
			<ConversationList
				class={current() && !wide() ? "hidden" : "flex"}
				items={items()}
				total={conversations().length}
				counts={counts()}
				filter={filter()}
				setFilter={setFilter}
				query={query()}
				setQuery={setQuery}
				selectedId={current()?.ID}
				searchRef={(el) => (search = el)}
				onSearchEnter={() => {
					const first = items()[0]
					if (first) navigate("chats", first.ID)
					else if (startNumber()) compose(startNumber())
				}}
				onNew={() => compose()}
				startNumber={startNumber()}
				onStart={() => startNumber() && compose(startNumber())}
			/>
			<NewConversation
				draft={draft()}
				close={() => setDraft(undefined)}
				start={start}
			/>
			<Show
				when={current()?.ID}
				keyed
				fallback={
					<Show when={wide()}>
						<div class="vt-detail flex-1 flex items-center justify-center text-stone-600 p-6 text-center">
							Press + to start a conversation.
						</div>
					</Show>
				}
			>
				{(_id) => (
					<ChatView
						conversation={current()!}
						prevHref={stepHref(-1)}
						nextHref={stepHref(1)}
					/>
				)}
			</Show>
		</>
	)
}
