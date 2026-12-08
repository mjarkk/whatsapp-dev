import { For, Show } from "solid-js"
import type { Conversation } from "@/services/state"
import { href } from "@/services/route"
import { unreadCount } from "@/services/seen"
import { displayNumber, formatWhen, initials, tint } from "@/lib/format"
import {
	lastActivity,
	lastMessage,
	messagePreview,
	profileName,
} from "@/lib/conversation"
import { cn } from "@/lib/utils"
import { flipRows } from "@/lib/motion"
import {
	FilterChips,
	IconButton,
	ListRow,
	SearchRow,
	Sidebar,
	SidebarHeader,
} from "../shell/nav"
import { PlusIcon } from "../shell/icons"

export type ChatFilter = "all" | "unread" | "open" | "failing"

const filterLabels: Record<ChatFilter, string> = {
	all: "All",
	unread: "Unread",
	open: "Window open",
	failing: "Failing",
}

export function ConversationList(props: {
	class?: string
	items: Array<Conversation>
	total: number
	counts: Record<ChatFilter, number>
	filter: ChatFilter
	setFilter: (filter: ChatFilter) => void
	query: string
	setQuery: (query: string) => void
	selectedId?: number
	searchRef: (el: HTMLInputElement) => void
	onSearchEnter: () => void
	onRandom: () => void
	startNumber?: string
	onStart: () => void
}) {
	let scroller!: HTMLDivElement
	flipRows(
		() => scroller,
		() => props.items,
	)
	return (
		<Sidebar class={props.class}>
			<SidebarHeader active="chats" />
			<SearchRow
				id="chat-search"
				label="Search conversations"
				value={props.query}
				onInput={props.setQuery}
				onEnter={props.onSearchEnter}
				ref={props.searchRef}
				placeholder={`Search ${props.total} conversations`}
				action={
					<IconButton label="New random customer" onClick={props.onRandom}>
						<PlusIcon />
					</IconButton>
				}
			/>
			<FilterChips
				options={(Object.keys(filterLabels) as Array<ChatFilter>).map(
					(key) => ({
						key,
						label: filterLabels[key],
						count: props.counts[key],
					}),
				)}
				value={props.filter}
				onChange={props.setFilter}
			/>
			<div
				ref={scroller}
				class="relative flex-1 min-h-0 overflow-y-auto border-t border-line"
			>
				<Show when={props.startNumber}>
					<button
						type="button"
						onClick={() => props.onStart()}
						class="w-full flex items-center gap-2.5 px-3.5 py-3 bg-transparent text-left text-teal-800 font-medium cursor-pointer hover:bg-paper active:transform-none anim-fade-in"
					>
						<span class="w-9.5 h-9.5 shrink-0 rounded-full bg-teal-100 flex items-center justify-center">
							<PlusIcon size={16} />
						</span>
						Start a chat as {props.startNumber}
					</button>
				</Show>
				<For each={props.items}>
					{(conversation) => (
						<ConversationRow
							conversation={conversation}
							selected={conversation.ID === props.selectedId}
						/>
					)}
				</For>
				<Show when={props.items.length === 0 && !props.startNumber}>
					<p class="m-0 px-4 py-6 text-stone-600 anim-fade-in">
						{props.total === 0
							? "No conversations yet. Press + to start one as a random customer."
							: "No conversation matches."}
					</p>
				</Show>
			</div>
			<div class="hidden md:block px-4 py-2.5 border-t border-line text-xs text-stone-600 font-mono">
				↑ ↓ switch · ⌘K search
			</div>
		</Sidebar>
	)
}

function ConversationRow(props: {
	conversation: Conversation
	selected: boolean
}) {
	const name = () => profileName(props.conversation)
	const unread = () => unreadCount(props.conversation)
	const last = () => lastMessage(props.conversation)
	return (
		<ListRow
			href={href("chats", props.conversation.ID)}
			selected={props.selected}
		>
			<span
				class="w-9.5 h-9.5 shrink-0 rounded-full flex items-center justify-center font-semibold text-[13px]"
				style={{ background: tint(props.conversation.ID) }}
			>
				{initials(name())}
			</span>
			<span class="flex-1 min-w-0 flex flex-col gap-px">
				<span class="flex gap-2">
					<span class="flex-1 min-w-0 font-semibold truncate">{name()}</span>
					<span
						class={cn(
							"text-xs transition-colors",
							unread() ? "text-teal-700 font-semibold" : "text-stone-600",
						)}
					>
						{formatWhen(lastActivity(props.conversation))}
					</span>
				</span>
				<span class="font-mono text-xs text-stone-600">
					{displayNumber(props.conversation.phoneNumber)}
				</span>
				<span class="flex gap-2 items-center">
					<span class="flex-1 min-w-0 text-[13px] text-stone-600 truncate">
						{last() ? messagePreview(last()!) : ""}
					</span>
					<Show when={props.conversation.failOutgoing}>
						<span
							title="Outgoing messages fail"
							class="text-[11px] font-semibold text-red-800 anim-fade-in"
						>
							FAIL
						</span>
					</Show>
					<Show when={unread()} keyed>
						{(count) => (
							<span class="min-w-5 h-5 px-1.5 box-border rounded-full bg-teal-700 text-white text-[11px] font-semibold flex items-center justify-center anim-pop">
								{count}
							</span>
						)}
					</Show>
				</span>
			</span>
		</ListRow>
	)
}
