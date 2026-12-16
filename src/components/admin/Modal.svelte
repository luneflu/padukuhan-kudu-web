<script lang="ts">
	interface Props {
		open?: boolean;
		title: string;
		children?: import('svelte').Snippet;
	}

	let { open = $bindable(false), title, children }: Props = $props();

	let dialog: HTMLDialogElement;

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) dialog.showModal();
		if (!open && dialog.open) dialog.close();
	});

	function onClose() {
		open = false;
	}
</script>

<dialog
	bind:this={dialog}
	onclose={onClose}
	oncancel={(event) => {
		event.preventDefault();
		open = false;
	}}
	class="m-auto w-[min(36rem,calc(100vw-2rem))] max-h-none overflow-visible bg-transparent p-0 backdrop:bg-ink/50"
>
	<div class="ed-well bg-paper-2 p-6 space-y-5">
		<h3 class="text-lg font-display font-semibold text-ink">{title}</h3>
		{@render children?.()}
	</div>
</dialog>
