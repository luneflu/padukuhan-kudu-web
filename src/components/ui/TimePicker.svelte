<script lang="ts">
	interface Props {
		value?: string;
		label?: string;
		/** Minute step shown in the right column. */
		step?: number;
		onchange?: (value: string) => void;
	}

	let { value = $bindable('08:00'), label = 'Jam', step = 15, onchange }: Props = $props();

	const hours = Array.from({ length: 24 }, (_, i) => String(i).padStart(2, '0'));
	const minutes = Array.from({ length: 60 / step }, (_, i) => String(i * step).padStart(2, '0'));

	let open = $state(false);
	let root: HTMLButtonElement;
	let hourCol: HTMLDivElement;
	let minuteCol: HTMLDivElement;

	let coords = $state({ top: 0, left: 0, width: 0 });
	let flip = $state(false);
	const PANEL_MAX = 240;

	const hh = $derived(value.slice(0, 2) || '00');
	const mm = $derived(value.slice(3, 5) || '00');

	function measure() {
		if (!root) return;
		const r = root.getBoundingClientRect();
		const below = window.innerHeight - r.bottom - 8;
		flip = below < PANEL_MAX && r.top > below;
		coords = {
			top: flip ? Math.max(8, r.top - 4 - PANEL_MAX) : r.bottom + 4,
			left: r.left,
			width: Math.max(r.width, 176),
		};
	}

	function toggle() {
		open = !open;
		if (open) {
			measure();
			requestAnimationFrame(() => {
				hourCol?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'center' });
				minuteCol?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'center' });
			});
		}
	}

	function setHour(h: string) {
		value = `${h}:${mm}`;
		onchange?.(value);
	}

	function setMinute(m: string) {
		value = `${hh}:${m}`;
		onchange?.(value);
		open = false;
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			open = false;
			return;
		}
		if (!open && (event.key === 'ArrowDown' || event.key === 'Enter' || event.key === ' ')) {
			event.preventDefault();
			toggle();
		}
	}

	function onDocumentPointerDown(event: PointerEvent) {
		if (open && !root.contains(event.target as Node) && !document.getElementById(panelId)?.contains(event.target as Node)) {
			open = false;
		}
	}

	const panelId = `timepanel-${Math.random().toString(36).slice(2, 8)}`;

	function reposition(event: Event) {
		if (!open) return;
		const panel = document.getElementById(panelId);
		if (event.type === 'scroll' && panel && panel.contains(event.target as Node)) return;
		measure();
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

<button
	bind:this={root}
	type="button"
	aria-haspopup="dialog"
	aria-expanded={open}
	aria-label={label}
	class="ed-input w-full flex items-center justify-between text-left cursor-pointer num"
	onclick={toggle}
	onkeydown={onKeydown}
>
	<span>{value || '—'}</span>
	<i
		class="fa-regular fa-clock text-[0.7rem] text-muted transition-transform duration-150"
		class:rotate-180={open}
		aria-hidden="true"></i>
</button>

{#if open}
	<div
		id={panelId}
		role="dialog"
		aria-label={label}
		style="top:{coords.top}px; left:{coords.left}px; width:{coords.width}px; max-height:{PANEL_MAX}px;"
		class="fixed z-50 overflow-hidden ed-well p-1.5 shadow-lift flex gap-1"
	>
		<div bind:this={hourCol} class="flex-1 overflow-auto space-y-0.5" role="listbox" aria-label="Jam">
			{#each hours as h (h)}
				<button
					type="button"
					role="option"
					aria-selected={h === hh}
					class="w-full px-3 py-2 rounded-[var(--radius-pill)] text-sm text-center cursor-pointer num"
					class:bg-green-soft={h === hh}
					class:hover:bg-paper-3={h !== hh}
					onclick={() => setHour(h)}
				>
					{h}
				</button>
			{/each}
		</div>
		<div class="w-px bg-rule shrink-0"></div>
		<div bind:this={minuteCol} class="flex-1 overflow-auto space-y-0.5" role="listbox" aria-label="Menit">
			{#each minutes as m (m)}
				<button
					type="button"
					role="option"
					aria-selected={m === mm}
					class="w-full px-3 py-2 rounded-[var(--radius-pill)] text-sm text-center cursor-pointer num"
					class:bg-green-soft={m === mm}
					class:hover:bg-paper-3={m !== mm}
					onclick={() => setMinute(m)}
				>
					{m}
				</button>
			{/each}
		</div>
	</div>
{/if}
