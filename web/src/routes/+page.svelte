<script lang="ts">
	import PasteForm from '$lib/components/PasteForm.svelte';
</script>

<div class="min-h-screen bg-background text-foreground">
	<header
		class="sticky top-0 z-20 border-b border-border bg-card shadow-[0_1px_12px_0_rgba(0,0,0,0.45)]"
	>
		<div class="mx-auto flex h-14 max-w-6xl items-center gap-3 px-6">
			<span class="text-xl font-semibold tracking-tight text-foreground">Pastor</span>
			<span class="text-border select-none">/</span>
			<span class="text-sm text-muted-foreground">Share text snippets instantly</span>
		</div>
	</header>

	<main class="mx-auto max-w-6xl px-6 py-10">
		<div class="flex items-start gap-8">
			<div class="min-w-0 flex-1">
				<PasteForm />
			</div>

			<aside class="w-72 shrink-0">
				<!-- <HotPastes /> -->
			</aside>
		</div>
	</main>
</div>
