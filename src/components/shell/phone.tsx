import { Show, type JSX } from "solid-js"
import { cn } from "@/lib/utils"

// PhoneFrame draws a phone on tablet and desktop; on a phone sized screen the content is the screen.
export function PhoneFrame(props: { children: JSX.Element; class?: string }) {
	return (
		<div
			class={cn(
				"h-full w-full box-border md:w-[360px] md:h-[min(720px,calc(100dvh-7rem))] md:min-h-[520px] md:shrink-0 md:rounded-[44px] md:bg-stone-900 md:p-3",
				props.class,
			)}
		>
			<div class="h-full flex flex-col overflow-hidden bg-chat md:rounded-[34px]">
				{props.children}
			</div>
		</div>
	)
}

export function BusinessAvatar(props: { class?: string }) {
	return (
		<span
			class={cn(
				"w-8.5 h-8.5 shrink-0 rounded-full bg-white text-teal-700 items-center justify-center font-bold text-[13px]",
				props.class ?? "flex",
			)}
		>
			WD
		</span>
	)
}

export function PhoneHeader(props: {
	leading?: JSX.Element
	avatar?: JSX.Element
	title: JSX.Element
	subtitle?: JSX.Element
	trailing?: JSX.Element
}) {
	return (
		<div class="flex items-center gap-2.5 px-3.5 pt-3 md:pt-8 pb-3 bg-teal-700 text-white shrink-0">
			{props.leading}
			{props.avatar ?? <BusinessAvatar />}
			<span class="flex-1 min-w-0 flex flex-col">
				<span class="font-semibold truncate">{props.title}</span>
				<Show when={props.subtitle}>
					<span class="text-xs opacity-90 truncate">{props.subtitle}</span>
				</Show>
			</span>
			{props.trailing}
		</div>
	)
}
