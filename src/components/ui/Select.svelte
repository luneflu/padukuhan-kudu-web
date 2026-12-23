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
	let panel: HTMLUListElement;

	// Fixed positioning escapes the modal's scroll container.
	let coords = $state({ top: 0, left: 0, width: 0 });
	let flip = $state(false);

	const PANEL_MAX = 240;
	const PANEL_MIN = 176;

	function measure() {
		if (!root) return;
		const r = root.getBoundingClientRect();
		const below = window.innerHeight - r.bottom - 8;
		flip = below < Math.min(PANEL_MAX, r.height * 4) && r.top > below;
		coords = {
			top: flip ? Math.max(8, r.top - 4 - PANEL_MAX) : r.bottom + 4,
			left: r.left,
			// A narrow trigger (badge) must not clip the longest option label.
			width: Math.max(r.width, PANEL_MIN),
		};
	}

	function reposition(event: Event) {
		if (!open) return;
		if (event.type === 'scroll' && panel && panel.contains(event.target as Node)) return;
		measure();
	}

	const current = $derived(options.find((o) => o.value === value));
	const shown = $derived(current?.label ?? placeholder ?? options[0]?.label ?? '—');

	function toggle() {
		open = !open;
		if (open) {
			measure();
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
		window.addEventListener('resize', reposition);
		window.addEventListener('scroll', reposition, true);
		return () => {
			document.removeEventListener('pointerdown', onDocumentPointerDown);
			window.removeEventListener('resize', reposition);
			window.removeEventListener('scroll', reposition, true);
		};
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
			bind:this={panel}
			role="listbox"
			aria-label={label}
			style="top:{coords.top}px; left:{coords.left}px; width:{coords.width}px; max-height:{PANEL_MAX}px;"
			class="fixed z-50 overflow-auto ed-well p-1.5 shadow-lift space-y-0.5"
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
