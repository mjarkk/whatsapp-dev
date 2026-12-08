import { createEffect, type JSX } from "solid-js"
import { cn } from "@/lib/utils"
import { CloseIcon } from "./icons"

export function Modal(props: {
	open: boolean
	onClose: () => void
	title: string
	children: JSX.Element
	// A sheet slides up from the bottom of a phone screen and closes on a tap above it.
	sheet?: boolean
}) {
	let dialog!: HTMLDialogElement

	createEffect(() => {
		if (props.open && !dialog.open) dialog.showModal()
		if (!props.open && dialog.open) dialog.close()
	})

	// A click on the backdrop targets the dialog itself.
	const onClick = (e: MouseEvent) => {
		if (
			props.sheet &&
			e.target === dialog &&
			e.clientY < dialog.getBoundingClientRect().top
		) {
			props.onClose()
		}
	}

	return (
		<dialog
			ref={dialog}
			onClose={() => props.onClose()}
			onClick={onClick}
			aria-label={props.title}
			class={cn(
				"p-0 text-stone-900 shadow-2xl",
				props.sheet
					? "sheet w-full max-w-none h-[calc(100dvh-6rem)] max-h-none mx-0 mb-0 mt-auto rounded-t-2xl border-0 bg-panel"
					: "w-[min(480px,calc(100vw-2rem))] max-h-[calc(100dvh-2rem)] rounded-2xl border border-solid border-line bg-white",
			)}
		>
			<div class="flex items-center justify-between px-5 pt-4">
				<h2 class="m-0 text-lg font-bold">{props.title}</h2>
				<button
					type="button"
					aria-label="Close"
					onClick={() => props.onClose()}
					class="w-10 h-10 -mr-2 border-0 rounded-lg bg-transparent text-stone-600 flex items-center justify-center cursor-pointer hover:bg-paper"
				>
					<CloseIcon />
				</button>
			</div>
			<div class="px-5 pb-5 pt-2">{props.children}</div>
		</dialog>
	)
}
