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
</script>

<div>
	<div class="grid grid-cols-3 gap-2">
		<Select bind:value={day} options={dayOpts} label="Tanggal" placeholder="Tgl" />
		<Select bind:value={month} options={monthOpts} label="Bulan" placeholder="Bulan" />
		<Select bind:value={year} options={yearOpts} label="Tahun" placeholder="Tahun" />
	</div>
	{#if invalid}
		<p class="text-xs text-error mt-1" role="alert">Tanggal tidak valid untuk bulan tersebut.</p>
	{/if}
	{@html `<span hidden aria-hidden="true">${label ?? ''}</span>`}
</div>
