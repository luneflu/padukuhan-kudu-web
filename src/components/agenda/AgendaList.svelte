<script lang="ts">
	import AcaraCard from './AcaraCard.svelte';
	import type { AgendaCalendar } from '../../lib/agenda/calendar.svelte';

	interface Props {
		vm: AgendaCalendar;
	}

	let { vm }: Props = $props();
</script>

{#if vm.loading}
	<p class="py-10 text-center text-muted">Memuat agenda…</p>
{:else if vm.shownDays.length === 0}
	<div class="ed-well bg-paper-2 px-6 py-10 text-center space-y-2">
		<i class="fa-regular fa-calendar-xmark text-2xl text-muted" aria-hidden="true"></i>
		<p class="text-ink font-medium">
			{vm.picked ? 'Tidak ada acara pada hari itu.' : 'Belum ada acara bulan ini.'}
		</p>
		<p class="text-sm text-muted">Silakan periksa bulan lain lewat tombol panah.</p>
	</div>
{:else}
	<div class="space-y-7">
		{#each vm.shownDays as day (day.iso)}
			<section class="space-y-3">
				<h3 class="flex flex-wrap items-baseline gap-2 border-b border-rule pb-2">
					{#if vm.hint(day.iso)}
						<span class="ed-tag-warm text-xs">{vm.hint(day.iso)}</span>
					{/if}
					<span class="font-display font-semibold text-ink capitalize">{vm.dayLabel(day.iso)}</span>
				</h3>

				<ul class="grid gap-3 list-none p-0 m-0">
					{#each day.items as a (a.id)}
						<li>
							<AcaraCard acara={a} time={vm.time(a)} onopen={() => vm.open(a)} />
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>
{/if}
