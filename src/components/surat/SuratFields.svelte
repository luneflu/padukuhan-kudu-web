<script lang="ts">
	import Select from '../ui/Select.svelte';
	import BirthDateInput from './BirthDateInput.svelte';
	import type { Option } from '../../lib/types';
	import { digitsOnly } from '../../lib/format';

	type Form = Record<string, string>;

	interface Props {
		form: Form;
		rtOpts: Option[];
		rwOpts: Option[];
		selectedRT?: { ketua: string } | undefined;
		selectedRW?: { ketua: string } | undefined;
		sending?: boolean;
		error?: string;
		onsubmit: (event: SubmitEvent) => void;
	}

	let { form = $bindable(), rtOpts, rwOpts, selectedRT, selectedRW, sending = false, error = '', onsubmit }: Props =
		$props();

	const kkInvalid = $derived(form.no_kk.length > 0 && form.no_kk.length !== 16);
	const nikInvalid = $derived(form.nik.length > 0 && form.nik.length !== 16);

	const opts = {
		jk: [
			{ value: 'Laki-laki', label: 'Laki-laki' },
			{ value: 'Perempuan', label: 'Perempuan' },
		],
		status: [
			{ value: 'Belum Kawin', label: 'Belum Kawin' },
			{ value: 'Kawin', label: 'Kawin' },
			{ value: 'Cerai Hidup', label: 'Cerai Hidup' },
			{ value: 'Cerai Mati', label: 'Cerai Mati' },
		],
		agama: [
			{ value: 'Islam', label: 'Islam' },
			{ value: 'Kristen', label: 'Kristen' },
			{ value: 'Katholik', label: 'Katholik' },
			{ value: 'Hindu', label: 'Hindu' },
			{ value: 'Budha', label: 'Budha' },
			{ value: 'Penghayat Kepercayaan', label: 'Penghayat Kepercayaan' },
		],
		pendidikan: [
			{ value: 'SD', label: 'SD' },
			{ value: 'SLTP', label: 'SLTP' },
			{ value: 'SLTA', label: 'SLTA' },
			{ value: 'Diploma', label: 'Diploma' },
			{ value: 'S1', label: 'S1' },
			{ value: 'S2', label: 'S2' },
			{ value: 'S3', label: 'S3' },
		],
		darah: [
			{ value: '-', label: 'Tidak tahu' },
			{ value: 'A', label: 'A' },
			{ value: 'B', label: 'B' },
			{ value: 'AB', label: 'AB' },
			{ value: 'O', label: 'O' },
		],
	};
</script>

<form {onsubmit} class="space-y-8">
	{#if error}
		<p class="ed-alert-error" role="alert">{error}</p>
	{/if}

	<fieldset class="space-y-4">
		<legend class="ed-label text-base text-ink-2 uppercase tracking-wide">Wilayah</legend>
		<div class="grid gap-4 sm:grid-cols-2">
			<div class="block">
				<span class="ed-label text-base text-ink-2">Pilih RT</span>
				<div class="mt-1">
					<Select bind:value={form.rt} options={rtOpts} label="RT" placeholder="Pilih RT" />
				</div>
				{#if selectedRT?.ketua}
					<p class="text-sm text-muted mt-1">Ketua RT: {selectedRT.ketua}</p>
				{/if}
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Pilih RW</span>
				<div class="mt-1">
					<Select bind:value={form.rw} options={rwOpts} label="RW" placeholder="Pilih RW" />
				</div>
				{#if selectedRW?.ketua}
					<p class="text-sm text-muted mt-1">Ketua RW: {selectedRW.ketua}</p>
				{/if}
			</div>
		</div>
	</fieldset>

	<fieldset class="space-y-4">
		<legend class="ed-label text-base text-ink-2 uppercase tracking-wide">Data pemohon</legend>
		<div class="grid gap-4 sm:grid-cols-2">
			<label class="block sm:col-span-2">
				<span class="ed-label text-base text-ink-2">Nama</span>
				<input
					bind:value={form.nama}
					required
					class="ed-input w-full mt-1"
					aria-describedby="nama-help"
				/>
				<p id="nama-help" class="text-sm text-muted mt-1">Tulis nama lengkap sesuai KTP.</p>
			</label>
			<label class="block">
				<span class="ed-label text-base text-ink-2">Tempat lahir</span>
				<input
					bind:value={form.tempat_lahir}
					required
					class="ed-input w-full mt-1"
					aria-describedby="tempat-help"
				/>
				<p id="tempat-help" class="text-sm text-muted mt-1">Contoh: Gunungkidul.</p>
			</label>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Tanggal lahir</span>
				<div class="mt-1"><BirthDateInput bind:value={form.tanggal_lahir} label="Tanggal lahir" /></div>
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Jenis kelamin</span>
				<div class="mt-1"><Select bind:value={form.jenis_kelamin} options={opts.jk} label="Jenis kelamin" /></div>
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Status perkawinan</span>
				<div class="mt-1"><Select bind:value={form.status_perkawinan} options={opts.status} label="Status perkawinan" /></div>
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Agama</span>
				<div class="mt-1"><Select bind:value={form.agama} options={opts.agama} label="Agama" /></div>
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Pendidikan</span>
				<div class="mt-1"><Select bind:value={form.pendidikan} options={opts.pendidikan} label="Pendidikan" /></div>
			</div>
			<div class="block">
				<span class="ed-label text-base text-ink-2">Golongan darah</span>
				<div class="mt-1"><Select bind:value={form.golongan_darah} options={opts.darah} label="Golongan darah" /></div>
			</div>
			<label class="block">
				<span class="ed-label text-base text-ink-2">Pekerjaan</span>
				<input
					bind:value={form.pekerjaan}
					required
					class="ed-input w-full mt-1"
					aria-describedby="kerja-help"
				/>
				<p id="kerja-help" class="text-sm text-muted mt-1">Contoh: Petani, Buruh, Wiraswasta.</p>
			</label>
			<label class="block sm:col-span-2">
				<span class="ed-label text-base text-ink-2">Alamat</span>
				<textarea
					bind:value={form.alamat}
					required
					rows="3"
					class="ed-input ed-textarea w-full mt-1"
					aria-describedby="alamat-help"
				></textarea>
				<p id="alamat-help" class="text-sm text-muted mt-1">
					Tulis alamat lengkap: RT, RW, dan dusun.
				</p>
			</label>
			<label class="block">
				<span class="ed-label text-base text-ink-2">
					No. KK
					<span class="text-muted num font-normal">({form.no_kk.length}/16)</span>
				</span>
				<input
					bind:value={form.no_kk}
					oninput={(e) => (form.no_kk = digitsOnly(e.currentTarget.value))}
					required
					inputmode="numeric"
					maxlength="16"
					placeholder="16 angka sesuai KK"
					class="ed-input w-full mt-1 num"
					class:border-error={kkInvalid}
					aria-invalid={kkInvalid}
					aria-describedby="kk-help"
				/>
				{#if kkInvalid}
					<p id="kk-help" class="text-sm text-error mt-1">Nomor KK harus 16 angka.</p>
				{/if}
			</label>
			<label class="block">
				<span class="ed-label text-base text-ink-2">
					NIK
					<span class="text-muted num font-normal">({form.nik.length}/16)</span>
				</span>
				<input
					bind:value={form.nik}
					oninput={(e) => (form.nik = digitsOnly(e.currentTarget.value))}
					required
					inputmode="numeric"
					maxlength="16"
					placeholder="16 angka sesuai KTP"
					class="ed-input w-full mt-1 num"
					class:border-error={nikInvalid}
					aria-invalid={nikInvalid}
					aria-describedby="nik-help"
				/>
				{#if nikInvalid}
					<p id="nik-help" class="text-sm text-error mt-1">NIK harus 16 angka.</p>
				{/if}
			</label>
			<label class="block sm:col-span-2">
				<span class="ed-label text-base text-ink-2">Keperluan</span>
				<textarea
					bind:value={form.keperluan}
					required
					rows="3"
					class="ed-input ed-textarea w-full mt-1"
					aria-describedby="keperluan-help"
				></textarea>
				<p id="keperluan-help" class="text-sm text-muted mt-1">
					Contoh: Keperluan pengajuan beasiswa, pembuatan KTP, atau bantuan sosial.
				</p>
			</label>
		</div>
	</fieldset>

	<!-- Honeypot: off-screen, not display:none, so bots still fill it. -->
	<div class="absolute -left-[9999px] top-auto h-px w-px overflow-hidden" aria-hidden="true">
		<label for="website">Website</label>
		<input id="website" tabindex="-1" autocomplete="off" bind:value={form.website} />
	</div>

	<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-rule">
		<p class="text-xs text-muted ed-label">
			<i class="fa-solid fa-lock mr-1" aria-hidden="true"></i>
			Data hanya dipakai untuk pembuatan surat. Butuh bantuan? Hubungi balai padukuhan.
		</p>
		<button type="submit" class="ed-btn-primary min-h-11 px-5 text-sm gap-2" disabled={sending}>
			<i class="fa-solid fa-paper-plane" aria-hidden="true"></i>
			<span>{sending ? 'Mengirim…' : 'Kirim permohonan'}</span>
		</button>
	</div>
</form>
