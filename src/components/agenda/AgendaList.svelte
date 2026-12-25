<script lang="ts">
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
							<button
								type="button"
								class="ed-well bg-paper-2 w-full min-h-16 px-5 py-4 flex items-start gap-4 text-left hover:border-ink transition-colors"
								onclick={() => vm.open(a)}
							>
								<span class="shrink-0 w-24 whitespace-nowrap num text-sm font-medium text-accent">{vm.time(a)}</span>
								<span class="min-w-0 flex-1 space-y-1">
									<span class="block font-medium text-ink">{a.judul}</span>
									{#if a.lokasi}
										<span class="ed-tag mt-1.5 inline-flex items-center gap-1.5 max-w-full">
											<i class="fa-solid fa-location-dot text-[0.65rem]" aria-hidden="true"></i>
											<span class="truncate">{a.lokasi}</span>
										</span>
									{/if}
								</span>
								<i class="fa-solid fa-chevron-right self-center text-xs text-muted" aria-hidden="true"></i>
							</button>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>
{/if}
