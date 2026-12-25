<script lang="ts">
	import type { Acara } from '../../lib/types';

	interface Props {
		acara: Acara;
		time: string;
		/** Public: the whole card is a button. Admin: inline action buttons instead. */
		onopen?: () => void;
		actions?: import('svelte').Snippet;
	}

	let { acara, time, onopen, actions }: Props = $props();
</script>

<svelte:element
	this={onopen ? 'button' : 'div'}
	type={onopen ? 'button' : undefined}
	class="ed-well bg-paper-2 w-full min-h-16 px-4 py-4 sm:px-5 flex flex-wrap items-start gap-x-4 gap-y-3 text-left hover:border-ink transition-colors"
	onclick={onopen}
>
	<span class="shrink-0 w-20 sm:w-24 whitespace-nowrap num text-sm font-medium text-accent">{time}</span>
	<span class="min-w-0 flex-1 basis-40 space-y-1">
		<span class="block font-medium text-ink">{acara.judul}</span>
		{#if acara.lokasi}
			<span class="ed-tag mt-1.5 inline-flex items-center gap-1.5 max-w-full">
				<i class="fa-solid fa-location-dot shrink-0 text-[0.65rem]" aria-hidden="true"></i>
				<span class="truncate">{acara.lokasi}</span>
			</span>
		{/if}
	</span>
	{#if actions}
		<span class="w-full shrink-0 sm:w-auto sm:self-center">{@render actions()}</span>
	{:else}
		<i class="fa-solid fa-chevron-right self-center text-xs text-muted" aria-hidden="true"></i>
	{/if}
</svelte:element>
