<script lang="ts">
	import { onMount } from 'svelte';
	import Select from '../ui/Select.svelte';
	import Modal from '../ui/Modal.svelte';
	import { UsersTable } from '../../lib/admin/users.svelte';

	const vm = new UsersTable();
	onMount(() => vm.load());

	const roleOpts = [
		{ value: 'admin', label: 'admin' },
		{ value: 'editor', label: 'editor' },
	];
</script>

<section class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-xl font-display font-semibold text-ink">Daftar pengguna</h2>
		<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={() => vm.create()}>
			<i class="fa-solid fa-plus" aria-hidden="true"></i>
			<span>Tambah pengguna</span>
		</button>
	</div>

	{#if vm.error}
		<p class="ed-alert-error" role="alert">{vm.error}</p>
	{/if}

	<div class="ed-well overflow-x-auto">
		<table class="w-full text-sm">
			<thead>
				<tr class="border-b border-rule text-left ed-label text-xs text-muted">
					<th class="px-4 py-3 font-medium">ID</th>
					<th class="px-4 py-3 font-medium">Nama</th>
					<th class="px-4 py-3 font-medium">Email</th>
					<th class="px-4 py-3 font-medium">Peran</th>
					<th class="px-4 py-3 font-medium text-right">Aksi</th>
				</tr>
			</thead>
			<tbody>
				{#if vm.loading}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Memuat…</td></tr>
				{:else if vm.users.length === 0}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Belum ada pengguna.</td></tr>
				{:else}
					{#each vm.users as u (u.id)}
						<tr class="border-b border-rule/60 last:border-0">
							<td class="px-4 py-3 num text-muted">{u.id}</td>
							<td class="px-4 py-3 text-ink">{u.name}</td>
							<td class="px-4 py-3 text-ink-2">{u.email}</td>
							<td class="px-4 py-3"><span class="ed-tag">{u.role}</span></td>
							<td class="px-4 py-3">
								<div class="flex justify-end gap-2">
									<button
										type="button"
										class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5"
										onclick={() => vm.edit(u)}
									>
										<i class="fa-solid fa-pen" aria-hidden="true"></i>
										<span>Ubah</span>
									</button>
									<button
										type="button"
										class="ed-btn-danger-ghost min-h-11 px-3 text-xs gap-1.5"
										onclick={() => {
										vm.confirmDelete(u);
									}}
									>
										<i class="fa-solid fa-trash" aria-hidden="true"></i>
										<span>Hapus</span>
									</button>
								</div>
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>
</section>

<Modal bind:open={vm.formOpen} title={vm.editing ? 'Ubah pengguna' : 'Pengguna baru'}>
	<form id="user-form" onsubmit={(e) => vm.save(e)} class="space-y-4">
		<div class="grid gap-4 sm:grid-cols-2">
			<label class="block">
				<span class="ed-label text-xs text-muted">Nama</span>
				<input bind:value={vm.form.name} required class="ed-input w-full mt-1" />
			</label>
			<label class="block">
				<span class="ed-label text-xs text-muted">Email</span>
				<input type="email" bind:value={vm.form.email} required class="ed-input w-full mt-1" />
			</label>
			<label class="block">
				<span class="ed-label text-xs text-muted">
					Kata sandi {vm.editing ? '(kosongkan bila tetap)' : ''}
				</span>
				<input
					type="password"
					bind:value={vm.form.password}
					required={!vm.editing}
					class="ed-input w-full mt-1"
				/>
			</label>
			<div class="block">
				<span class="ed-label text-xs text-muted">Peran</span>
				<div class="mt-1">
					<Select
						bind:value={vm.form.role}
						label="Peran"
						options={roleOpts}
					/>
				</div>
			</div>
		</div>
	</form>

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.formOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button type="submit" form="user-form" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" disabled={vm.saving}>
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i>
				<span>{vm.saving ? 'Menyimpan…' : 'Simpan'}</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.deleteOpen} title="Hapus pengguna">
	{#if vm.deleteTarget}
		<p class="text-sm text-ink-2">
			Hapus <strong class="text-ink">{vm.deleteTarget.name}</strong> ({vm.deleteTarget.email})? Tindakan ini
			dapat dibatalkan hanya lewat pemulihan basis data.
		</p>
	{/if}

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.deleteOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button
				type="button"
				class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
				onclick={() => vm.remove()}
				disabled={vm.deleting}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>{vm.deleting ? 'Menghapus…' : 'Hapus'}</span>
			</button>
		</div>
	{/snippet}
</Modal>
