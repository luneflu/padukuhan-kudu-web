<script lang="ts">
	import { onMount } from 'svelte';
	import AgendaList from './AgendaList.svelte';
	import MonthGrid from './MonthGrid.svelte';
	import AcaraModal from './AcaraModal.svelte';
	import { AgendaCalendar } from '../../lib/agenda/calendar.svelte';

	const vm = new AgendaCalendar();
	onMount(() => vm.load());
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div
			role="tablist"
			aria-label="Tampilan agenda"
			class="flex flex-wrap gap-2"
		>
			<button
				type="button"
				role="tab"
				aria-selected={vm.view === 'agenda'}
				class={vm.view === 'agenda' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
				onclick={() => vm.setView('agenda')}
			>
				<i class="fa-solid fa-list" aria-hidden="true"></i>
				<span>Agenda</span>
			</button>
			<button
				type="button"
				role="tab"
				aria-selected={vm.view === 'grid'}
				class={vm.view === 'grid' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
				onclick={() => vm.setView('grid')}
			>
				<i class="fa-regular fa-calendar" aria-hidden="true"></i>
				<span>Kalender</span>
			</button>
		</div>

		<div class="flex items-center gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-3 text-sm"
				onclick={() => vm.shiftMonth(-1)}
				aria-label="Bulan sebelumnya"
			>
				<i class="fa-solid fa-chevron-left" aria-hidden="true"></i>
			</button>
			<span class="min-w-40 text-center font-display font-semibold text-ink capitalize">{vm.monthLabel}</span>
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-3 text-sm"
				onclick={() => vm.shiftMonth(1)}
				aria-label="Bulan berikutnya"
			>
				<i class="fa-solid fa-chevron-right" aria-hidden="true"></i>
			</button>
			<button type="button" class="ed-btn-secondary min-h-11 px-3 text-sm gap-2" onclick={() => vm.today()}>
				<i class="fa-solid fa-calendar-day" aria-hidden="true"></i>
				<span>Hari ini</span>
			</button>
		</div>
	</div>

	{#if vm.error}<p class="ed-alert-error" role="alert">{vm.error}</p>{/if}

	{#if vm.view === 'grid'}
		<MonthGrid {vm} />
	{/if}

	<AgendaList {vm} />
</div>

<AcaraModal {vm} />
