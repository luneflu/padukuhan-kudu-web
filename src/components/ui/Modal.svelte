<script lang="ts">
	interface Props {
		open?: boolean;
		title: string;
		children?: import('svelte').Snippet;
		/** Sticky action row, stays visible while the body scrolls. */
		footer?: import('svelte').Snippet;
	}

	let { open = $bindable(false), title, children, footer }: Props = $props();

	let dialog: HTMLDialogElement;
	let closing = $state(false);

	const reduced = () =>
		typeof window !== 'undefined' &&
		window.matchMedia('(prefers-reduced-motion: reduce)').matches;

	function close() {
		if (!dialog?.open || closing) return;
		open = false;
		if (reduced()) {
			dialog.close();
			return;
		}
		closing = true;
		window.setTimeout(() => {
			closing = false;
			dialog.close();
		}, 180);
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			dialog.showModal();
			closing = false;
		}
		if (!open && dialog.open && !closing) close();
	});
</script>

<dialog
	bind:this={dialog}
	onclose={() => (open = false)}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	onclick={(event) => {
		if (event.target === dialog) close();
	}}
	class="m-auto w-[min(36rem,calc(100vw-2rem))] max-h-none overflow-visible bg-transparent p-0"
	class:closing
>
	<div class="ed-well bg-paper-2 flex max-h-[calc(100dvh-2rem)] flex-col">
		<h3 class="min-w-full shrink-0 border-b border-rule px-6 py-4 text-lg font-display font-semibold text-ink">
			{title}
		</h3>
		<div class="min-h-0 overflow-y-auto overscroll-contain px-6 py-5 space-y-5">
			{@render children?.()}
		</div>
		{#if footer}
			<div class="shrink-0 border-t border-rule bg-paper-2 px-6 py-4">
				{@render footer()}
			</div>
		{/if}
	</div>
</dialog>

<style>
	dialog[open] {
		animation: modal-in var(--dur-long) var(--ease-out);
	}

	dialog[open]::backdrop {
		animation: backdrop-in var(--dur-short) var(--ease-out);
	}

	dialog[open].closing {
		animation: modal-out 180ms var(--ease-out) forwards;
	}

	dialog[open].closing::backdrop {
		animation: backdrop-out 180ms var(--ease-out) forwards;
	}

	@keyframes modal-in {
		from {
			opacity: 0;
			transform: translateY(1.25rem) scale(0.985);
		}
	}

	@keyframes modal-out {
		to {
			opacity: 0;
			transform: translateY(0.75rem) scale(0.99);
		}
	}

	@keyframes backdrop-in {
		from {
			opacity: 0;
		}
	}

	@keyframes backdrop-out {
		to {
			opacity: 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		dialog[open],
		dialog[open]::backdrop,
		dialog[open].closing,
		dialog[open].closing::backdrop {
			animation: none;
		}
	}
</style>
