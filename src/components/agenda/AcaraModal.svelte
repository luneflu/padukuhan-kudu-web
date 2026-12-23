<script lang="ts">
	import Modal from '../ui/Modal.svelte';
	import type { AgendaCalendar } from '../../lib/agenda/calendar.svelte';
	import { fmtLongDate } from '../../lib/format';

	interface Props {
		vm: AgendaCalendar;
	}

	let { vm }: Props = $props();
</script>

<Modal bind:open={vm.detailOpen} title="Detail acara">
	{#if vm.detail}
		<div class="space-y-4">
			<div>
				<h4 class="text-lg font-display font-semibold text-ink">{vm.detail.judul}</h4>
				<p class="text-sm text-muted capitalize">{fmtLongDate(vm.detail.tanggal)}</p>
			</div>

			<dl class="grid gap-3 text-sm">
				<div>
					<dt class="ed-label text-xs text-muted">Waktu</dt>
					<dd class="text-ink num">{vm.time(vm.detail)}{vm.detail.seharian ? '' : ' WIB'}</dd>
				</div>
				{#if vm.detail.lokasi}
					<div>
						<dt class="ed-label text-xs text-muted">Lokasi</dt>
						<dd class="text-ink">{vm.detail.lokasi}</dd>
					</div>
				{/if}
				{#if vm.detail.deskripsi}
					<div>
						<dt class="ed-label text-xs text-muted">Keterangan</dt>
						<dd class="text-ink-2 whitespace-pre-line">{vm.detail.deskripsi}</dd>
					</div>
				{/if}
			</dl>
		</div>
	{/if}

	{#snippet footer()}
		<div class="flex justify-end">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.detailOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Tutup</span>
			</button>
		</div>
	{/snippet}
</Modal>
