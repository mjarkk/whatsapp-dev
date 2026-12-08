import { createSignal, createUniqueId, For, Show } from "solid-js"
import { getUrl } from "@/services/fetch"
import { toast } from "@/services/toast"
import { conversations, info } from "@/services/state"
import { href } from "@/services/route"
import { digitsOnly, displayNumber } from "@/lib/format"
import { lastActivity, profileName } from "@/lib/conversation"
import { cn } from "@/lib/utils"
import { ListRow, Sidebar, SidebarHeader } from "../shell/nav"
import { PhoneFrame, PhoneHeader } from "../shell/phone"
import { MessageList } from "../conversations/singleMessage"

interface Example {
	title: string
	body: (to: string, text: string) => object
	hasText: boolean
}

const examples: Array<Example> = [
	{
		title: "Send a text message",
		hasText: true,
		body: (to, text) => ({
			messaging_product: "whatsapp",
			to,
			type: "text",
			text: { body: text },
		}),
	},
	{
		title: "Send the hello_world template",
		hasText: false,
		body: (to) => ({
			messaging_product: "whatsapp",
			to,
			type: "template",
			template: { name: "hello_world", language: { code: "en_US" } },
		}),
	},
]

const absolute = (path: string) => new URL(getUrl(path), location.href)

interface Result {
	status: number
	body: string
}

function AgentDocs(props: { class?: string }) {
	const titleId = createUniqueId()
	const docs = () => absolute("/docs").toString()
	const instruction = () =>
		`whatsapp-dev runs at ${absolute("/").origin}. To test WhatsApp flows, read ${docs()} and use its curl API.`

	const copy = async () => {
		await navigator.clipboard.writeText(instruction())
		toast.success("Instruction copied")
	}

	return (
		<section
			aria-labelledby={titleId}
			class={cn(
				"flex flex-col gap-2 p-3.5 rounded-xl bg-white border border-line text-[13px] text-stone-600",
				props.class,
			)}
		>
			<h2 id={titleId} class="m-0 text-sm font-semibold text-stone-900">
				For coding agents
			</h2>
			<p class="m-0">
				Claude and other agents can play the customer, the business app and Meta
				without this UI, with short curl commands. The docs are Markdown at{" "}
				<a
					href={docs()}
					target="_blank"
					class="font-mono text-teal-700 underline-offset-2 hover:underline"
				>
					/docs
				</a>
				.
			</p>
			<button
				type="button"
				onClick={copy}
				class="self-start h-8 px-2.5 rounded-md bg-stone-900 text-white text-xs cursor-pointer hover:bg-stone-700"
			>
				Copy instruction for CLAUDE.md
			</button>
		</section>
	)
}

export function ApiExamples(props: { selectedId?: number }) {
	const example = () => examples[props.selectedId ?? 0] ?? examples[0]
	const [to, setTo] = createSignal("")
	const [text, setText] = createSignal("Hello world!")
	const [result, setResult] = createSignal<Result>()

	const fallbackRecipient = () =>
		[...conversations()].sort((a, b) => lastActivity(b) - lastActivity(a))[0]
			?.phoneNumber ?? "31612345678"
	const recipient = () => digitsOnly(to()) || fallbackRecipient()
	const preview = () =>
		conversations().find((c) => c.phoneNumber === recipient())

	const url = () => absolute(`/v18.0/${info.phoneNumberID}/messages`).toString()
	const body = () => JSON.stringify(example().body(recipient(), text()))
	const curl = () =>
		`curl -i -X POST \\\n  ${url()} \\\n  -H 'Authorization: Bearer ${info.graphToken}' \\\n  -H 'Content-Type: application/json' \\\n  -d '${body()}'`

	const send = async (e: SubmitEvent) => {
		e.preventDefault()
		const response = await window.fetch(url(), {
			method: "POST",
			headers: {
				Authorization: `Bearer ${info.graphToken}`,
				"Content-Type": "application/json",
			},
			body: body(),
		})
		let responseBody = await response.text()
		try {
			responseBody = JSON.stringify(JSON.parse(responseBody), null, 2)
		} catch {
			// Not JSON, show it as it came.
		}
		setResult({ status: response.status, body: responseBody })
	}

	const copy = async () => {
		await navigator.clipboard.writeText(curl())
		toast.success("curl command copied")
	}

	return (
		<>
			<Sidebar class="hidden md:flex">
				<SidebarHeader active="api" title="API examples" />
				<p class="m-0 px-4 pb-3 text-[13px] text-stone-600">
					Real requests against this mock. Point your app at{" "}
					<span class="font-mono">{absolute("/").origin}</span> instead of
					https://graph.facebook.com.
				</p>
				<div class="border-t border-line">
					<For each={examples}>
						{(ex, idx) => (
							<ListRow href={href("api", idx())} selected={example() === ex}>
								<span class="flex flex-col gap-0.5">
									<span class="font-semibold">{ex.title}</span>
									<span class="font-mono text-xs text-stone-600">
										POST /v18.0/…/messages
									</span>
								</span>
							</ListRow>
						)}
					</For>
				</div>
				<AgentDocs class="m-3" />
			</Sidebar>

			<main class="vt-detail flex-1 min-w-0 h-full overflow-y-auto">
				<div class="md:hidden bg-panel border-b border-line">
					<SidebarHeader active="api" title="API examples" />
					<div
						role="tablist"
						aria-label="Examples"
						class="flex gap-1.5 px-3 pb-3 overflow-x-auto"
					>
						<For each={examples}>
							{(ex, idx) => (
								<a
									href={href("api", idx())}
									role="tab"
									aria-selected={example() === ex}
									class={cn(
										"shrink-0 h-9 px-3 rounded-full border text-xs flex items-center no-underline",
										example() === ex
											? "bg-teal-700 border-teal-700 text-white"
											: "bg-white border-field text-stone-900",
									)}
								>
									{ex.title}
								</a>
							)}
						</For>
					</div>
				</div>
				<div class="min-h-full box-border flex flex-col lg:flex-row lg:items-start lg:justify-center gap-8 p-4 md:p-6">
					<div class="hidden lg:flex flex-col items-center gap-3.5">
						<p class="m-0 text-[13px] text-stone-600">
							Arrives at{" "}
							<strong class="text-stone-900">
								{preview() ? profileName(preview()!) : "a new customer"}
							</strong>{" "}
							· {displayNumber(recipient())}
						</p>
						<PhoneFrame>
							<PhoneHeader
								title={info.displayName || "WhatsApp Dev"}
								subtitle="Business account"
							/>
							<MessageList
								messages={preview()?.messages ?? []}
								interactive={false}
							/>
						</PhoneFrame>
					</div>

					<form
						onSubmit={send}
						class="w-full max-w-[520px] mx-auto lg:mx-0 lg:pt-9 flex flex-col gap-4"
					>
						<h2 class="m-0 text-xl font-bold">{example().title}</h2>
						<label class="flex flex-col gap-1.5 text-[13px] text-stone-600">
							To
							<input
								value={to()}
								onInput={(e) => setTo(e.currentTarget.value)}
								placeholder={displayNumber(fallbackRecipient())}
								list="api-recipients"
								class="h-10 px-3 rounded-lg border border-field bg-white text-stone-900 font-mono outline-none focus:border-teal-700"
							/>
							<datalist id="api-recipients">
								<For each={conversations()}>
									{(c) => (
										<option value={displayNumber(c.phoneNumber)}>
											{profileName(c)}
										</option>
									)}
								</For>
							</datalist>
						</label>
						<Show when={example().hasText}>
							<label class="flex flex-col gap-1.5 text-[13px] text-stone-600">
								Message
								<input
									value={text()}
									onInput={(e) => setText(e.currentTarget.value)}
									class="h-10 px-3 rounded-lg border border-field bg-white text-stone-900 outline-none focus:border-teal-700"
								/>
							</label>
						</Show>
						<button
							type="submit"
							class="self-start h-10 px-4.5 rounded-lg bg-teal-700 text-white font-semibold cursor-pointer hover:bg-teal-800"
						>
							Send request
						</button>

						<div class="rounded-xl bg-stone-900 text-stone-200 overflow-hidden">
							<div class="flex items-center py-1.5 pr-1.5 pl-3.5 border-b border-stone-700">
								<span class="flex-1 text-xs text-stone-300">curl</span>
								<button
									type="button"
									onClick={copy}
									class="h-8 px-2.5 rounded-md bg-stone-800 text-stone-200 text-xs cursor-pointer hover:bg-stone-700"
								>
									Copy
								</button>
							</div>
							<pre class="m-0 px-3.5 py-3 text-xs leading-relaxed whitespace-pre-wrap break-all">
								{curl()}
							</pre>
						</div>

						<Show when={result()} keyed>
							{(r) => (
								<div class="rounded-2xl bg-white border border-line overflow-hidden anim-rise">
									<div class="flex items-center gap-2 px-3.5 py-2.5 border-b border-[#f0ebe1]">
										<span class="font-semibold">Response</span>
										<span
											class={cn(
												"ml-auto font-mono text-xs px-2 py-0.5 rounded-md",
												r.status < 400
													? "bg-teal-100 text-teal-800"
													: "bg-red-100 text-red-800",
											)}
										>
											{r.status}
										</span>
									</div>
									<pre class="m-0 px-3.5 py-3 text-xs leading-normal text-stone-700 whitespace-pre-wrap break-all">
										{r.body}
									</pre>
								</div>
							)}
						</Show>

						<AgentDocs class="md:hidden" />
					</form>
				</div>
			</main>
		</>
	)
}
