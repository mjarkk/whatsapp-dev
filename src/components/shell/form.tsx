export const field =
	"w-full box-border h-10 px-3 rounded-lg border border-field bg-white text-stone-900 outline-none focus:border-teal-700"
export const labelClass = "flex flex-col gap-1.5 text-[13px] text-stone-600"

export function FormActions(props: { onCancel: () => void; submit: string }) {
	return (
		<div class="flex justify-end gap-2 mt-2">
			<button
				type="button"
				onClick={() => props.onCancel()}
				class="h-10 px-4 rounded-lg border border-field bg-white text-stone-900 cursor-pointer hover:bg-paper"
			>
				Cancel
			</button>
			<button
				type="submit"
				class="h-10 px-4 rounded-lg bg-teal-700 text-white font-semibold cursor-pointer hover:bg-teal-800"
			>
				{props.submit}
			</button>
		</div>
	)
}
