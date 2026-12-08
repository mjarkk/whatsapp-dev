import {
	createEffect,
	createMemo,
	createSignal,
	For,
	Index,
	on,
	Show,
} from "solid-js"
import { createStore, reconcile } from "solid-js/store"
import { fetch, post } from "@/services/fetch"
import { versions } from "@/services/events"
import { href, navigate, replaceRoute, wide } from "@/services/route"
import { info } from "@/services/state"
import { DBModel } from "@/lib/types"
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
import { PhoneFrame, PhoneHeader } from "../shell/phone"
import { Modal } from "../shell/modal"
import { ChevronLeftIcon, PlusIcon, TrashIcon } from "../shell/icons"

const rejectReasons = [
	"INVALID_FORMAT",
	"ABUSIVE_CONTENT",
	"INCORRECT_CATEGORY",
	"PROMOTIONAL",
	"SCAM",
	"TAG_CONTENT_MISMATCH",
	"CATEGORY_NOT_AVAILABLE",
]

type Status = "APPROVED" | "PENDING" | "REJECTED"

const reviewOutcomes: Array<Status> = ["APPROVED", "PENDING", "REJECTED"]

interface Template extends DBModel {
	name: string
	language: string
	category: string
	status: Status
	rejectedReason: string
	header: string | null
	body: string
	footer: string | null
	templateCustomButtons: Array<DBModel & { text: string }>
}

type Filter = "all" | Status

const filterLabels: Record<Filter, string> = {
	all: "All",
	APPROVED: "Approved",
	PENDING: "Pending",
	REJECTED: "Rejected",
}

const pills: Record<Status, string> = {
	APPROVED: "bg-teal-100 text-teal-800",
	PENDING: "bg-amber-100 text-amber-800",
	REJECTED: "bg-red-100 text-red-800",
}

function StatusPill(props: { status: Status }) {
	return (
		<span
			class={cn(
				"shrink-0 text-[11px] font-semibold px-2 py-0.5 rounded-full transition-colors duration-300",
				pills[props.status],
			)}
		>
			{filterLabels[props.status] ?? props.status}
		</span>
	)
}

const language = (t: Template) => t.language || "any language"
const matches = (f: Filter) => (t: Template) => f === "all" || t.status === f

export function Templates(props: { selectedId?: number }) {
	const [store, setStore] = createStore({ list: [] as Array<Template> })
	const templates = () => store.list
	const [filter, setFilter] = createSignal<Filter>("all")
	const [query, setQuery] = createSignal("")
	const [creating, setCreating] = createSignal(false)
	let scroller!: HTMLDivElement

	const load = async () => {
		const response = await fetch("/api/templates")
		setStore("list", reconcile(await response.json(), { key: "ID" }))
	}
	createEffect(on(() => versions.templates, load))

	const list = createMemo(() => {
		const q = query().trim().toLowerCase()
		return templates().filter(
			(t) => matches(filter())(t) && (!q || t.name.toLowerCase().includes(q)),
		)
	})

	const current = createMemo(() =>
		templates().find((t) => t.ID === props.selectedId),
	)
	// As in chats.tsx: the shown template goes into the URL so a status change does not swap it.
	createEffect(() => {
		const first = list()[0]
		if (wide() && !current() && first) replaceRoute("templates", first.ID)
	})
	flipRows(() => scroller, list)

	const setStatus = async (template: Template, status: Status, reason = "") => {
		await post(`/api/templates/${template.ID}/status`, { status, reason })
		load()
	}

	const remove = async (template: Template) => {
		if (!confirm(`Delete the template ${template.name}?`)) return
		await fetch(`/api/templates/${template.ID}`, { method: "DELETE" })
		setStore("list", (prev) => prev.filter((t) => t.ID !== template.ID))
		navigate("templates")
	}

	return (
		<>
			<Sidebar class={current() && !wide() ? "hidden" : "flex"}>
				<SidebarHeader active="templates" title="Templates" />
				<SearchRow
					id="template-search"
					label="Search templates"
					value={query()}
					onInput={setQuery}
					placeholder="Search templates"
					action={
						<IconButton label="New template" onClick={() => setCreating(true)}>
							<PlusIcon />
						</IconButton>
					}
				/>
				<FilterChips
					options={(Object.keys(filterLabels) as Array<Filter>).map((key) => ({
						key,
						label: filterLabels[key],
						count: templates().filter(matches(key)).length,
					}))}
					value={filter()}
					onChange={setFilter}
				/>
				<div
					ref={scroller}
					class="relative flex-1 min-h-0 overflow-y-auto border-t border-line"
				>
					<For
						each={list()}
						fallback={
							<p class="m-0 px-4 py-6 text-stone-600 anim-fade-in">
								{templates().length === 0
									? "No templates yet. Press + to add one."
									: "No template matches."}
							</p>
						}
					>
						{(t) => (
							<ListRow
								href={href("templates", t.ID)}
								selected={t.ID === current()?.ID}
							>
								<span class="flex-1 min-w-0 flex flex-col gap-0.5">
									<span class="flex gap-2 items-center">
										<span class="flex-1 min-w-0 font-mono font-medium truncate">
											{t.name}
										</span>
										<StatusPill status={t.status} />
									</span>
									<span class="text-xs text-stone-600">
										{t.category} · {language(t)}
									</span>
								</span>
							</ListRow>
						)}
					</For>
				</div>
			</Sidebar>
			<Show
				when={current()?.ID}
				keyed
				fallback={
					<Show when={wide()}>
						<div class="vt-detail flex-1 flex items-center justify-center text-stone-600 p-6">
							No template selected.
						</div>
					</Show>
				}
			>
				{(_id) => (
					<TemplateDetail
						template={current()!}
						setStatus={(status, reason) =>
							setStatus(current()!, status, reason)
						}
						remove={() => remove(current()!)}
					/>
				)}
			</Show>
			<NewTemplate
				open={creating()}
				close={() => setCreating(false)}
				created={(template) => {
					setStore("list", (prev) => [...prev, template])
					navigate("templates", template.ID)
				}}
			/>
		</>
	)
}

function TemplateBubble(props: { template: Template }) {
	return (
		<div class="self-start max-w-[260px] rounded-[10px] bg-white overflow-hidden">
			<div class="px-2.5 py-2">
				<Show when={props.template.header}>
					<div class="font-semibold mb-0.5">{props.template.header}</div>
				</Show>
				<div class="leading-snug whitespace-pre-line break-words">
					{props.template.body}
				</div>
				<Show when={props.template.footer}>
					<div class="text-[11px] text-stone-600 mt-1">
						{props.template.footer}
					</div>
				</Show>
			</div>
			<For each={props.template.templateCustomButtons}>
				{(btn) => (
					<div class="h-8.5 border-t border-[#ede7dd] text-teal-700 font-medium flex items-center justify-center">
						{btn.text}
					</div>
				)}
			</For>
		</div>
	)
}

function TemplateDetail(props: {
	template: Template
	setStatus: (status: Status, reason?: string) => void
	remove: () => void
}) {
	const [reason, setReason] = createSignal(
		props.template.rejectedReason || rejectReasons[0],
	)
	const variables = () =>
		(props.template.body.match(/\{\{\d+\}\}/g) || []).length
	const reviewIndex = () => reviewOutcomes.indexOf(props.template.status)

	return (
		<div class="vt-detail flex-1 min-w-0 h-full overflow-y-auto">
			<div class="min-h-full box-border flex flex-col lg:flex-row lg:items-start lg:justify-center gap-8 p-4 md:p-6">
				<div class="hidden lg:flex flex-col items-center gap-3.5">
					<p class="m-0 text-[13px] text-stone-600">
						How <strong class="text-stone-900">{props.template.name}</strong>{" "}
						looks to the customer
					</p>
					<PhoneFrame>
						<PhoneHeader
							title={info.displayName || "WhatsApp Dev"}
							subtitle="Business account"
						/>
						<div class="flex-1 p-3 flex flex-col">
							<TemplateBubble template={props.template} />
						</div>
					</PhoneFrame>
				</div>

				<div class="w-full max-w-[460px] mx-auto lg:mx-0 lg:pt-9 flex flex-col gap-4.5">
					<a
						href={href("templates")}
						class="md:hidden flex items-center gap-1 text-teal-700 no-underline -ml-1 h-11"
					>
						<ChevronLeftIcon size={18} /> Templates
					</a>
					<div class="flex items-center gap-2.5">
						<h2 class="m-0 flex-1 font-mono text-xl font-medium break-all">
							{props.template.name}
						</h2>
						<StatusPill status={props.template.status} />
					</div>
					<dl class="m-0 grid grid-cols-[96px_minmax(0,1fr)] gap-x-3 gap-y-2">
						<dt class="text-stone-600">Category</dt>
						<dd class="m-0">{props.template.category}</dd>
						<dt class="text-stone-600">Language</dt>
						<dd class="m-0">{language(props.template)}</dd>
						<dt class="text-stone-600">Variables</dt>
						<dd class="m-0">{variables() || "none"}</dd>
					</dl>
					<div class="lg:hidden rounded-2xl bg-chat p-3 flex flex-col">
						<TemplateBubble template={props.template} />
					</div>

					<section class="rounded-2xl bg-white border border-line p-4 flex flex-col gap-3">
						<h3 class="m-0 text-xs font-semibold uppercase tracking-wider text-stone-600">
							Simulate Meta's review
						</h3>
						<div
							role="radiogroup"
							aria-label="Review outcome"
							class="relative grid grid-cols-3 gap-1 p-1 rounded-lg bg-paper"
						>
							<Show when={reviewIndex() !== -1}>
								<span
									aria-hidden="true"
									class="absolute top-1 bottom-1 left-1 w-[calc((100%-1rem)/3)] rounded-md bg-white shadow-sm transition-transform duration-250 ease-[cubic-bezier(0.2,0.8,0.2,1)]"
									style={{
										transform: `translateX(calc(${reviewIndex()} * (100% + 0.25rem)))`,
									}}
								/>
							</Show>
							<For each={reviewOutcomes}>
								{(status) => (
									<button
										type="button"
										role="radio"
										aria-checked={props.template.status === status}
										onClick={() =>
											props.setStatus(
												status,
												status === "REJECTED" ? reason() : "",
											)
										}
										class={cn(
											"relative h-10 md:h-8.5 rounded-md bg-transparent font-medium cursor-pointer",
											props.template.status === status
												? "text-stone-900"
												: "text-stone-600 hover:text-stone-900",
										)}
									>
										{filterLabels[status]}
									</button>
								)}
							</For>
						</div>
						<Show when={props.template.status === "REJECTED"}>
							<label
								for="reject-reason"
								class="text-[13px] text-stone-600 anim-rise"
							>
								Rejection reason
							</label>
							<select
								id="reject-reason"
								value={reason()}
								onChange={(e) => {
									setReason(e.currentTarget.value)
									props.setStatus("REJECTED", e.currentTarget.value)
								}}
								class="-mt-1.5 h-10 px-2 rounded-lg border border-field bg-white anim-rise"
							>
								<For each={rejectReasons}>
									{(r) => <option value={r}>{r}</option>}
								</For>
							</select>
						</Show>
						<p class="m-0 text-xs text-stone-600">
							Changing it sends a message_template_status_update webhook.
						</p>
					</section>

					<button
						type="button"
						onClick={() => props.remove()}
						class="self-start flex items-center gap-1.5 h-10 px-3 rounded-lg border border-red-200 bg-transparent text-red-800 cursor-pointer hover:bg-red-50"
					>
						<TrashIcon size={16} /> Delete template
					</button>
				</div>
			</div>
		</div>
	)
}

const field =
	"w-full box-border h-10 px-3 rounded-lg border border-field bg-white text-stone-900 outline-none focus:border-teal-700"
const labelClass = "flex flex-col gap-1.5 text-[13px] text-stone-600"

const emptyForm = () => ({
	name: "hello_world_2",
	header: "",
	body: "",
	footer: "",
	buttons: [] as Array<string>,
})

function NewTemplate(props: {
	open: boolean
	close: () => void
	created: (template: Template) => void
}) {
	const [form, setForm] = createStore(emptyForm())

	const close = () => {
		setForm(emptyForm())
		props.close()
	}

	const submit = async (e: SubmitEvent) => {
		e.preventDefault()
		const response = await post("/api/templates", {
			name: form.name,
			header: form.header || null,
			body: form.body,
			footer: form.footer || null,
			templateCustomButtons: form.buttons.map((text) => ({ text })),
		})
		props.created(await response.json())
		close()
	}

	return (
		<Modal open={props.open} onClose={close} title="New template">
			<form onSubmit={submit} class="flex flex-col gap-3">
				<label class={labelClass}>
					Name
					<input
						value={form.name}
						onInput={(e) => setForm("name", e.currentTarget.value)}
						class={cn(field, "font-mono")}
					/>
				</label>
				<label class={labelClass}>
					Header
					<input
						value={form.header}
						onInput={(e) => setForm("header", e.currentTarget.value)}
						placeholder="Optional"
						class={field}
					/>
				</label>
				<label class={labelClass}>
					Body
					<textarea
						value={form.body}
						onInput={(e) => setForm("body", e.currentTarget.value)}
						placeholder="Hi {{1}}, your order {{2}} has shipped."
						rows={4}
						class={cn(field, "h-auto py-2 resize-y")}
					/>
				</label>
				<label class={labelClass}>
					Footer
					<input
						value={form.footer}
						onInput={(e) => setForm("footer", e.currentTarget.value)}
						placeholder="Optional"
						class={field}
					/>
				</label>
				<Index each={form.buttons}>
					{(text, idx) => (
						<div class="flex items-end gap-2 anim-rise">
							<label class={cn(labelClass, "flex-1")}>
								Quick reply button {idx + 1}
								<input
									value={text()}
									onInput={(e) =>
										setForm("buttons", idx, e.currentTarget.value)
									}
									class={field}
								/>
							</label>
							<button
								type="button"
								aria-label={`Remove button ${idx + 1}`}
								onClick={() =>
									setForm("buttons", (b) => b.filter((_, i) => i !== idx))
								}
								class="w-10 h-10 shrink-0 rounded-lg bg-transparent text-stone-600 flex items-center justify-center cursor-pointer hover:bg-paper"
							>
								<TrashIcon size={16} />
							</button>
						</div>
					)}
				</Index>
				<button
					type="button"
					onClick={() =>
						setForm("buttons", (b) => [...b, `Button ${b.length + 1}`])
					}
					class="self-start h-9 px-3 rounded-lg border border-field bg-white text-stone-900 cursor-pointer hover:bg-paper"
				>
					Add a quick reply button
				</button>
				<div class="flex justify-end gap-2 mt-2">
					<button
						type="button"
						onClick={close}
						class="h-10 px-4 rounded-lg border border-field bg-white text-stone-900 cursor-pointer hover:bg-paper"
					>
						Cancel
					</button>
					<button
						type="submit"
						class="h-10 px-4 rounded-lg bg-teal-700 text-white font-semibold cursor-pointer hover:bg-teal-800"
					>
						Create
					</button>
				</div>
			</form>
		</Modal>
	)
}
