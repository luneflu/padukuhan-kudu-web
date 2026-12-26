<script lang="ts">
	import Select from '../ui/Select.svelte';
	import { statusMeta, STATUSES } from '../../lib/admin/surat.svelte';
	import { fmtDate } from '../../lib/format';
	import type { Surat, SuratStatus } from '../../lib/types';

	interface Props {
		surat: Surat;
		onopen: () => void;
		onstatus: (next: SuratStatus) => void;
	}

	let { surat, onopen, onstatus }: Props = $props();

	const statusOpts = STATUSES.map((s) => ({ value: s.value, label: s.label, icon: s.icon }));
</script>

<article class="ed-well bg-paper-2 p-4 space-y-2">
	<div class="flex items-baseline justify-between gap-2 text-xs text-muted num">
		<span class="truncate">{surat.nomor}</span>
		<span class="shrink-0">{fmtDate(surat.created_at)}</span>
	</div>

	<p class="m-0 text-base font-medium text-ink">{surat.nama}</p>
	<p class="m-0 text-sm text-ink-2 line-clamp-2">{surat.keperluan}</p>

	<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
		<Select
			value={surat.status}
			options={statusOpts}
			label={`Status ${surat.nomor}`}
			triggerClass={`${statusMeta(surat.status).cls} cursor-pointer whitespace-nowrap text-xs`}
			onchange={(v) => onstatus(v as SuratStatus)}
		/>

		<div class="flex gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5" onclick={onopen}>
				<i class="fa-solid fa-eye" aria-hidden="true"></i>
				<span>Detail</span>
			</button>
			<a href={`/api/surat-pengantar/${surat.id}/pdf`} class="ed-btn-primary min-h-11 px-3 text-xs gap-1.5">
				<i class="fa-solid fa-file-pdf" aria-hidden="true"></i>
				<span>PDF</span>
			</a>
		</div>
	</div>
</article>
