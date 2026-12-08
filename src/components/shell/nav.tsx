import { createEffect, For, Show, type JSX } from "solid-js"
import { href, type Section } from "@/services/route"
import { cn } from "@/lib/utils"
import { reducedMotion } from "@/lib/motion"
import { AccountIcon, ChatsIcon, CodeIcon, TemplatesIcon } from "./icons"

const sections: Array<{
	key: Section
	label: string
	icon: () => JSX.Element
}> = [
	{ key: "chats", label: "Chats", icon: () => <ChatsIcon /> },
	{ key: "templates", label: "Templates", icon: () => <TemplatesIcon /> },
	{ key: "account", label: "Account", icon: () => <AccountIcon /> },
	{ key: "api", label: "API examples", icon: () => <CodeIcon /> },
]

export function SidebarHeader(props: { active: Section; title?: string }) {
	return (
		<>
			<div class="flex items-center gap-0.5 pl-4 pr-3 pt-3 pb-1">
				<span class="flex-1 font-bold text-teal-700">wa·dev</span>
				<nav aria-label="Sections" class="flex gap-0.5">
					<For each={sections}>
						{(s) => (
							<a
								href={href(s.key)}
								aria-label={s.label}
								title={s.label}
								aria-current={s.key === props.active ? "page" : undefined}
								class={cn(
									"w-11 h-11 md:w-9 md:h-9 rounded-lg flex items-center justify-center",
									s.key === props.active
										? "bg-line text-teal-700"
										: "text-stone-600 hover:bg-selected",
								)}
							>
								{s.icon()}
							</a>
						)}
					</For>
				</nav>
			</div>
			<Show when={props.title}>
				<h1 class="m-0 px-4 pt-1.5 pb-2.5 text-xl font-bold">{props.title}</h1>
			</Show>
		</>
	)
}

export function Sidebar(props: { class?: string; children: JSX.Element }) {
	return (
		<aside
			class={cn(
				"flex-col w-full md:w-80 md:shrink-0 h-full min-h-0 border-r border-line bg-panel",
				props.class,
			)}
		>
			{props.children}
		</aside>
	)
}

export function FilterChips<K extends string>(props: {
	options: Array<{ key: K; label: string; count: number }>
	value: K
	onChange: (key: K) => void
}) {
	return (
		<div
			role="group"
			aria-label="Filter"
			class="flex gap-1.5 px-3 pb-2.5 overflow-x-auto whitespace-nowrap md:flex-wrap"
		>
			<For each={props.options}>
				{(o) => (
					<button
						type="button"
						aria-pressed={o.key === props.value}
						onClick={() => props.onChange(o.key)}
						class={cn(
							"h-8 md:h-7 px-2.5 rounded-full text-xs border border-solid cursor-pointer shrink-0",
							o.key === props.value
								? "bg-teal-700 border-teal-700 text-white"
								: "bg-white border-field text-stone-900 hover:bg-selected",
						)}
					>
						{o.label} <span class="opacity-75">{o.count}</span>
					</button>
				)}
			</For>
		</div>
	)
}

// data-row marks it for flipRows in lib/motion.ts.
export function ListRow(props: {
	href: string
	selected: boolean
	children: JSX.Element
}) {
	let el!: HTMLAnchorElement
	createEffect(() => {
		if (props.selected)
			el.scrollIntoView({
				block: "nearest",
				behavior: reducedMotion() ? "instant" : "smooth",
			})
	})
	return (
		<a
			ref={el}
			data-row
			href={props.href}
			aria-current={props.selected ? "true" : undefined}
			class={cn(
				"flex gap-2.5 items-center w-full box-border px-3.5 py-2.5 border-l-3 no-underline text-stone-900",
				props.selected
					? "bg-selected border-l-teal-700"
					: "border-l-transparent hover:bg-paper",
			)}
		>
			{props.children}
		</a>
	)
}

export function SearchRow(props: {
	id: string
	label: string
	value: string
	onInput: (value: string) => void
	onEnter?: () => void
	placeholder: string
	ref?: (el: HTMLInputElement) => void
	action?: JSX.Element
}) {
	return (
		<div class="flex gap-1.5 px-3 pb-2.5">
			<label for={props.id} class="sr-only">
				{props.label}
			</label>
			<input
				id={props.id}
				ref={props.ref}
				type="search"
				value={props.value}
				onInput={(e) => props.onInput(e.currentTarget.value)}
				onKeyDown={(e) => {
					if (e.key !== "Enter" || !props.onEnter) return
					// Without it the keypress lands in whatever onEnter focused, and submits a form there.
					e.preventDefault()
					props.onEnter()
				}}
				placeholder={props.placeholder}
				class="flex-1 min-w-0 h-11 md:h-9.5 px-3 rounded-lg border border-solid border-field bg-white outline-none focus:border-teal-700"
			/>
			{props.action}
		</div>
	)
}

export function IconButton(props: {
	label: string
	onClick?: () => void
	children: JSX.Element
	tone?: "primary" | "ghost"
	class?: string
}) {
	return (
		<button
			type="button"
			aria-label={props.label}
			title={props.label}
			onClick={() => props.onClick?.()}
			class={cn(
				"w-11 h-11 md:w-9.5 md:h-9.5 shrink-0 rounded-lg border-0 flex items-center justify-center cursor-pointer",
				props.tone === "ghost"
					? "bg-transparent text-stone-600 hover:bg-selected"
					: "bg-teal-700 text-white hover:bg-teal-800",
				props.class,
			)}
		>
			{props.children}
		</button>
	)
}

export function Switch(props: { on: boolean; danger?: boolean }) {
	return (
		<span
			aria-hidden="true"
			class={cn(
				"w-10 h-5.5 shrink-0 box-border p-0.75 rounded-full flex transition-colors duration-200",
				props.on
					? props.danger
						? "bg-red-700"
						: "bg-teal-700"
					: "bg-stone-400",
			)}
		>
			<span
				class={cn(
					"w-4 h-4 rounded-full bg-white shadow-sm transition-transform duration-200 ease-out",
					props.on && "translate-x-4.5",
				)}
			/>
		</span>
	)
}
