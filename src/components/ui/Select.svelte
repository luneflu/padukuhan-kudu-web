<script lang="ts">
	import type { Option } from '../../lib/types';

	interface Props {
		value?: string;
		options: Option[];
		label?: string;
		id?: string;
		placeholder?: string;
		/** Fired after a pick, with the new value. */
		onchange?: (value: string) => void;
		/** Replaces the default ed-input trigger styling (e.g. a compact badge). */
		triggerClass?: string;
	}

	let { value = $bindable(''), options, label, id, placeholder, onchange, triggerClass }: Props =
		$props();

	let open = $state(false);
	let activeIndex = $state(0);
	let root: HTMLDivElement;

	const PANEL_MAX = 240;
	// A narrow trigger (badge) must not clip the longest option label.
	const PANEL_MIN = 176;

	const current = $derived(options.find((o) => o.value === value));
	const shown = $derived(current?.label ?? placeholder ?? options[0]?.label ?? '—');

	function toggle() {
		open = !open;
		if (open) {
			activeIndex = Math.max(
				0,
				options.findIndex((o) => o.value === value)
			);
		}
	}

	function pick(option: Option) {
		value = option.value;
		open = false;
		onchange?.(option.value);
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			open = false;
			return;
		}
		if (!open && (event.key === 'ArrowDown' || event.key === 'Enter' || event.key === ' ')) {
			event.preventDefault();
			open = true;
			return;
		}
		if (!open) return;
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			activeIndex = (activeIndex + 1) % options.length;
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			activeIndex = (activeIndex - 1 + options.length) % options.length;
		} else if (event.key === 'Enter' || event.key === ' ') {
			event.preventDefault();
			pick(options[activeIndex]);
		}
	}

	function onDocumentPointerDown(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) open = false;
	}

	$effect(() => {
		if (!open) return;
		document.addEventListener('pointerdown', onDocumentPointerDown);
		return () => document.removeEventListener('pointerdown', onDocumentPointerDown);
	});
</script>

<div class="relative" bind:this={root}>
	<button
		type="button"
		{id}
		aria-haspopup="listbox"
		aria-expanded={open}
		aria-label={label}
		class={triggerClass ??
			'ed-input w-full flex items-center justify-between text-left cursor-pointer'}
		class:cursor-pointer={!!triggerClass}
		onclick={toggle}
		onkeydown={onKeydown}
	>
		<span class="inline-flex items-center gap-2 align-middle whitespace-nowrap" class:opacity-60={!current}>
			{#if current?.icon}
				<i class={`fa-solid ${current.icon}`} aria-hidden="true"></i>
			{/if}
			{shown}
		</span>
		<i
			class="fa-solid fa-chevron-down shrink-0 text-[0.65rem] text-muted transition-transform duration-150"
			class:rotate-180={open}
			aria-hidden="true"></i>
	</button>

	{#if open}
		<ul
			role="listbox"
			aria-label={label}
			style="min-width:{PANEL_MIN}px; max-height:{PANEL_MAX}px;"
			class="absolute left-0 top-full z-50 mt-1 w-full overflow-auto ed-well p-1.5 shadow-lift space-y-0.5"
		>
			{#each options as option, index (option.value)}
				<li
					role="option"
					aria-selected={option.value === value}
					tabindex="-1"
					class="px-3 py-2.5 rounded-[var(--radius-pill)] text-sm cursor-pointer flex items-center justify-between gap-2"
					class:bg-green-soft={option.value === value}
					class:bg-paper-3={index === activeIndex && option.value !== value}
					onpointerdown={(event) => event.preventDefault()}
					onclick={() => pick(option)}
					onmouseenter={() => (activeIndex = index)}
					onkeydown={(event) => {
						if (event.key === 'Enter' || event.key === ' ') {
							event.preventDefault();
							pick(option);
						}
					}}
				>
					<span class="flex items-center gap-2">
						{#if option.icon}<i class={`fa-solid ${option.icon}`} aria-hidden="true"></i>{/if}
						{option.label}
					</span>
				</li>
			{/each}
		</ul>
	{/if}
</div>
