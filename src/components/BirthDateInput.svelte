<script lang="ts">
	import Select from './admin/Select.svelte';

	interface Props {
		value?: string;
		label?: string;
	}

	let { value = $bindable(''), label }: Props = $props();

	const months = [
		'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
		'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
	];

	const maxYear = new Date().getFullYear();
	const years = Array.from({ length: maxYear - 1900 + 1 }, (_, i) => String(maxYear - i));

	const dayOpts = Array.from({ length: 31 }, (_, i) => ({
		value: String(i + 1).padStart(2, '0'),
		label: String(i + 1),
	}));
	const monthOpts = months.map((m, i) => ({ value: String(i + 1).padStart(2, '0'), label: m }));
	const yearOpts = years.map((y) => ({ value: y, label: y }));

	const [initY, initM, initD] = (value || '').split('-');
	let day = $state(initD ?? '');
	let month = $state(initM ?? '');
	let year = $state(initY ?? '');

	const invalid = $derived(
		Boolean(day && month && year) &&
			new Date(Number(year), Number(month) - 1, Number(day)).getMonth() !== Number(month) - 1
	);

	$effect(() => {
		value = day && month && year && !invalid ? `${year}-${month}-${day}` : '';
	});

	// Fast typing for people who know their birth date by heart.
	let typed = $state('');

	function applyTyped(raw: string) {
		typed = raw;
		const parts = raw.split(/[^0-9]+/).filter(Boolean);
		if (parts.length !== 3) return;
		const [d, m, y] = parts;
		if (y.length !== 4) return;
		const dd = d.padStart(2, '0');
		const mm = m.padStart(2, '0');
		if (Number(dd) < 1 || Number(dd) > 31) return;
		if (Number(mm) < 1 || Number(mm) > 12) return;
		if (Number(y) < 1900 || Number(y) > maxYear) return;
		day = dd;
		month = mm;
		year = y;
	}
</script>

<div>
	<div class="grid grid-cols-[1fr_1.6fr_1.2fr] gap-2">
		<Select bind:value={day} options={dayOpts} label={`${label ?? 'Tanggal'} — hari`} placeholder="Tgl" />
		<Select bind:value={month} options={monthOpts} label={`${label ?? 'Tanggal'} — bulan`} placeholder="Bulan" />
		<Select bind:value={year} options={yearOpts} label={`${label ?? 'Tanggal'} — tahun`} placeholder="Tahun" />
	</div>
	{#if invalid}
		<p class="text-sm text-error mt-1" role="alert">Tanggal tidak valid untuk bulan tersebut.</p>
	{/if}
	<input
		value={typed}
		oninput={(e) => applyTyped(e.currentTarget.value)}
		inputmode="numeric"
		placeholder="Atau ketik: 17-08-1965"
		aria-label={`${label ?? 'Tanggal lahir'} — ketik cepat`}
		class="ed-input w-full mt-2 num"
	/>
</div>
