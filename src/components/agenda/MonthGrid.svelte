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
	<div class="grid grid-cols-7 gap-0.5 sm:gap-1">
		{#each vm.weekdays as w, i (w)}
			<div
				class="py-2 text-center ed-label text-xs"
				class:text-error={i === 6}
				class:text-muted={i !== 6}
			>
				{w}
			</div>
		{/each}

		{#each cells as c (c.iso)}
			{#if !c.inMonth}
				<div class="min-h-12"></div>
			{:else}
				<button
					type="button"
					class={[
						'min-h-11 sm:min-h-12 rounded-[var(--radius-card)] flex flex-col items-center justify-center gap-1 border transition-colors',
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
					<span
						class="num text-sm font-medium"
						class:font-bold={c.isSunday}
						class:text-error={c.isSunday && c.iso !== vm.picked}
					>{c.day}</span>
					<span class="flex h-1.5 items-center gap-0.5" aria-hidden="true">
						{#each Array(Math.min(c.count, 3)) as _, i (i)}
							<span
								class="h-1.5 w-1.5 rounded-full"
								class:bg-accent={c.iso !== vm.picked}
								class:bg-paper={c.iso === vm.picked}
							></span>
						{/each}
						{#if c.count > 3}
							<span
								class="h-1.5 w-1.5 rounded-full opacity-45"
								class:bg-accent={c.iso !== vm.picked}
								class:bg-paper={c.iso === vm.picked}
							></span>
						{/if}
					</span>
				</button>
			{/if}
		{/each}
	</div>

	{#if vm.picked}
		<p class="text-sm text-muted">
			Menampilkan acara <strong class="text-ink capitalize">{vm.dayLabel(vm.picked)}</strong>.
		</p>
	{/if}
</div>
