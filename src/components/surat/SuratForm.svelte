<script lang="ts">
	import { onMount } from 'svelte';
	import SuratFields from './SuratFields.svelte';
	import RiwayatList from './RiwayatList.svelte';
	import { SuratForm } from '../../lib/surat/form.svelte';
	import { WilayahSource } from '../../lib/surat/wilayah.svelte';

	const vm = new SuratForm();
	const wilayah = new WilayahSource();

	$effect(() => {
		JSON.stringify(vm.form);
		vm.scheduleSave();
	});

	onMount(() => {
		vm.loadDraft();
		wilayah.load();
		vm.loadMine();
		vm.openRiwayatFromUrl();
	});
</script>

<div role="tablist" aria-label="Bagian formulir surat" class="flex flex-wrap gap-2 border-b border-rule pb-4">
	<button
		type="button"
		role="tab"
		aria-selected={vm.tab === 'form'}
		class={vm.tab === 'form' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
		onclick={() => (vm.tab = 'form')}
	>
		<i class="fa-solid fa-pen-to-square" aria-hidden="true"></i>
		<span>Ajukan surat</span>
	</button>
	<button
		type="button"
		role="tab"
		aria-selected={vm.tab === 'riwayat'}
		class={vm.tab === 'riwayat' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
		onclick={() => (vm.tab = 'riwayat')}
	>
		<i class="fa-solid fa-clock-rotate-left" aria-hidden="true"></i>
		<span>Riwayat {vm.mine.length > 0 ? `(${vm.mine.length})` : ''}</span>
	</button>
</div>

<div class="mt-6">
	{#if vm.tab === 'form'}
		<SuratFields
			bind:form={vm.form}
			rtOpts={wilayah.rtOpts}
			rwOpts={wilayah.rwOpts}
			selectedRT={wilayah.findRT(vm.form.rt)}
			selectedRW={wilayah.findRW(vm.form.rw)}
			sending={vm.sending}
			error={vm.error}
			onsubmit={(e) => vm.submit(e)}
		/>
	{:else}
		<RiwayatList
			bind:items={vm.mine}
			loading={vm.mineLoading}
			nomor={vm.nomor}
			onBackToForm={() => vm.backToForm()}
			onChanged={() => vm.loadMine()}
		/>
	{/if}
</div>
