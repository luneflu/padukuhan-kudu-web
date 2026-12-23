<script lang="ts">
	import type { AgendaCalendar } from '../../lib/agenda/calendar.svelte';

	interface Props {
		vm: AgendaCalendar;
	}

	let { vm }: Props = $props();

	// Only the current month is tappable; lead/tail cells are decoration.
	const cells = $derived(vm.cells);
</script>

<div class="space-y-4">
	<div class="grid grid-cols-7 gap-1">
		{#each vm.weekdays as w (w)}
			<div class="py-2 text-center ed-label text-xs text-muted">{w}</div>
		{/each}

		{#each cells as c (c.iso)}
			{#if !c.inMonth}
				<div class="min-h-12"></div>
			{:else}
				<button
					type="button"
					class={[
						'min-h-12 rounded-[var(--radius-card)] flex flex-col items-center justify-center gap-1 border transition-colors',
						c.iso === vm.picked
							? 'bg-ink text-paper border-ink'
							: c.isToday
								? 'bg-green-soft text-ink border-green'
								: 'bg-paper-2 text-ink border-rule hover:border-ink',
					].join(' ')}
					onclick={() => vm.pick(c.iso)}
					aria-pressed={c.iso === vm.picked}
					aria-label={`${vm.dayLabel(c.iso)}${c.count ? `, ${c.count} acara` : ', tidak ada acara'}`}
				>
					<span class="num text-sm font-medium">{c.day}</span>
					<span
						class="h-1.5 w-1.5 rounded-full"
						class:bg-accent={c.count > 0 && c.iso !== vm.picked}
						class:bg-paper={c.count > 0 && c.iso === vm.picked}
						class:opacity-0={c.count === 0}
						aria-hidden="true"
					></span>
				</button>
			{/if}
		{/each}
	</div>

	{#if vm.picked}
		<p class="text-sm text-muted">
			Menampilkan acara <strong class="text-ink capitalize">{vm.dayLabel(vm.picked)}</strong>.
			<button type="button" class="underline text-ink" onclick={() => vm.pick(vm.picked)}>Tampilkan semua</button>
		</p>
	{/if}
</div>
