import { createSignal, For, type Accessor } from "solid-js"
import { cn } from "@/lib/utils"

interface Toast {
	id: number
	kind: "error" | "success"
	text: string
	leaving: Accessor<boolean>
}

const [toasts, setToasts] = createSignal<Array<Toast>>([])
let lastId = 0

function push(kind: Toast["kind"], text: string) {
	const id = ++lastId
	const [leaving, setLeaving] = createSignal(false)
	setToasts((list) => [...list, { id, kind, text, leaving }])
	setTimeout(() => {
		setLeaving(true)
		setTimeout(() => setToasts((list) => list.filter((t) => t.id !== id)), 200)
	}, 4000)
}

export const toast = {
	error: (text: string) => push("error", text),
	success: (text: string) => push("success", text),
}

export function Toaster() {
	return (
		<div
			role="status"
			aria-live="polite"
			class="fixed bottom-4 right-4 left-4 sm:left-auto z-50 flex flex-col gap-2 sm:max-w-sm"
		>
			<For each={toasts()}>
				{(t) => (
					<div
						class={cn(
							"px-4 py-3 rounded-xl shadow-lg border text-sm break-words",
							t.kind === "error"
								? "bg-red-50 border-red-200 text-red-900"
								: "bg-white border-line text-stone-900",
							t.leaving() ? "anim-toast-out" : "anim-toast-in",
						)}
					>
						{t.text}
					</div>
				)}
			</For>
		</div>
	)
}
