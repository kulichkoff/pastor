<script lang="ts">
	interface PasteFormProps {
		onPasteCreated?: () => void;
	}

	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	let { onPasteCreated }: PasteFormProps = $props();

	const inputCls =
		'w-full rounded-md border border-border bg-input px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-ring transition-shadow';
</script>

<form class="space-y-5">
	<div class="space-y-1">
		<h2 class="text-sm font-semibold text-foreground">New paste</h2>
		<p class="text-xs text-muted-foreground">Fill in the details and hit create.</p>
	</div>

	<div class="space-y-1.5">
		<label for="title" class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
			Title
		</label>
		<input id="title" type="text" placeholder="Descriptive title..." class={inputCls} />
	</div>

	<div class="space-y-1.5">
		<label for="content" class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
			Content
		</label>
		<textarea
			id="content"
			placeholder="Paste your code here..."
			rows={14}
			class={`${inputCls} resize-y font-mono`}
		></textarea>
	</div>

	<div class="grid grid-cols-2 gap-4">
		<div class="space-y-1.5">
			<label for="category" class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
				Category
			</label>
			<input id="category" type="text" placeholder="Development" class={inputCls} />
		</div>

		<div class="space-y-1.5">
			<label for="tags" class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
				Tags
			</label>
			<input id="tags" type="text" placeholder="sveltekit, go, api" class={inputCls} />
		</div>
	</div>

	<button
		type="submit"
		class="inline-flex items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-opacity hover:opacity-90 focus:ring-2 focus:ring-ring focus:ring-offset-2 focus:ring-offset-background focus:outline-none"
	>
		Create paste
	</button>
</form>
