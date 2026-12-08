import { createEffect, on } from "solid-js"
import { createStore } from "solid-js/store"
import { cn } from "@/lib/utils"
import { Modal } from "../shell/modal"
import { field, FormActions, labelClass } from "../shell/form"
import type { ConversationDraft } from "./actions"

// The modal is open while there is a draft.
export function NewConversation(props: {
	draft?: ConversationDraft
	close: () => void
	start: (draft: ConversationDraft) => void
}) {
	const [form, setForm] = createStore<ConversationDraft>({
		phoneNumber: "",
		profileName: "",
		message: "",
	})
	createEffect(
		on(
			() => props.draft,
			(draft) => draft && setForm(draft),
		),
	)

	const submit = (e: SubmitEvent) => {
		e.preventDefault()
		props.start({ ...form })
	}

	return (
		<Modal open={!!props.draft} onClose={props.close} title="New conversation">
			<form onSubmit={submit} class="flex flex-col gap-3">
				<label class={labelClass}>
					Phone number
					<input
						type="tel"
						required
						autofocus
						value={form.phoneNumber}
						onInput={(e) => setForm("phoneNumber", e.currentTarget.value)}
						class={cn(field, "font-mono")}
					/>
				</label>
				<label class={labelClass}>
					Profile name
					<input
						value={form.profileName}
						onInput={(e) => setForm("profileName", e.currentTarget.value)}
						class={field}
					/>
				</label>
				<label class={labelClass}>
					First message
					<input
						required
						value={form.message}
						onInput={(e) => setForm("message", e.currentTarget.value)}
						class={field}
					/>
				</label>
				<FormActions onCancel={props.close} submit="Start conversation" />
			</form>
		</Modal>
	)
}
