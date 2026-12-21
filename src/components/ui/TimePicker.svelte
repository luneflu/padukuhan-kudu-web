<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import flatpickr from 'flatpickr';
	import 'flatpickr/dist/flatpickr.min.css';

	interface Props {
		value?: string;
		label?: string;
		onchange?: (value: string) => void;
	}

	let { value = $bindable('08:00'), label = 'Jam', onchange }: Props = $props();

	let input: HTMLInputElement;
	let fp: flatpickr.Instance | undefined;

	onMount(() => {
		fp = flatpickr(input, {
			enableTime: true,
			noCalendar: true,
			dateFormat: 'H:i',
			time_24hr: true,
			defaultDate: value,
			minuteIncrement: 15,
			disableMobile: true,
			onChange: (_dates, str) => {
				value = str;
				onchange?.(str);
			},
		});
	});

	// Keep the picker in sync when the bound value changes from outside.
	$effect(() => {
		const v = value;
		if (fp && v && fp.input.value !== v) fp.setDate(v, false);
	});

	onDestroy(() => fp?.destroy());
</script>

<div class="relative">
	<input
		bind:this={input}
		type="text"
		aria-label={label}
		readonly
		class="ed-input w-full cursor-pointer"
		placeholder="HH:MM"
	/>
	<i
		class="fa-regular fa-clock pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted"
		aria-hidden="true"></i>
</div>

<style>
	:global(.flatpickr-calendar.noCalendar) {
		width: 12rem;
		border-radius: var(--radius-card);
		border-color: var(--color-rule);
		background: var(--color-paper-2);
		box-shadow: var(--shadow-lift);
	}

	:global(.flatpickr-calendar.noCalendar .flatpickr-time) {
		height: auto;
		border: 0;
		padding: 0.25rem;
	}

	:global(.flatpickr-time .numInputWrapper input.numInput) {
		font-family: var(--font-mono, monospace);
		font-size: 0.95rem;
		color: var(--color-ink);
		background: transparent;
	}

	:global(.flatpickr-time .numInputWrapper span.arrowUp::after) {
		border-bottom-color: var(--color-muted);
	}

	:global(.flatpickr-time .numInputWrapper span.arrowDown::after) {
		border-top-color: var(--color-muted);
	}

	:global(.flatpickr-time input:hover),
	:global(.flatpickr-time input:focus),
	:global(.flatpickr-time .numInputWrapper span:hover) {
		background: var(--color-paper-3);
		border-radius: var(--radius-pill);
	}
</style>
