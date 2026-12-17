<script lang="ts">
	import { onMount } from 'svelte';
	import { navigate } from 'astro:transitions/client';
	import Select from './Select.svelte';
	import Modal from './Modal.svelte';

	type User = {
		id: number;
		name: string;
		email: string;
		role: string;
		created_at: string;
		updated_at: string;
	};

	let users = $state<User[]>([]);
	let error = $state('');
	let loading = $state(true);

	let formOpen = $state(false);
	let editing = $state<User | null>(null);
	let form = $state({ name: '', email: '', password: '', role: 'admin' });
	let saving = $state(false);

	let deleteTarget = $state<User | null>(null);
	let deleteOpen = $state(false);
	let deleting = $state(false);

	const api = (path: string, init?: RequestInit) =>
		fetch(path, {
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			...init,
		});

	async function load() {
		loading = true;
		error = '';
		try {
			const res = await api('/api/users');
			if (res.status === 401) {
				await navigate('/admin/login');
				return;
			}
			const body = await res.json();
			users = body.data ?? [];
		} catch (e) {
			error = String(e);
		} finally {
			loading = false;
		}
	}

	function startCreate() {
		editing = null;
		form = { name: '', email: '', password: '', role: 'admin' };
		formOpen = true;
	}

	function startEdit(u: User) {
		editing = u;
		form = { name: u.name, email: u.email, password: '', role: u.role };
		formOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		saving = true;
		try {
			const payload: Record<string, unknown> = { ...form };
			if (editing && !form.password) delete payload.password;

			const res = editing
				? await api(`/api/users/${editing.id}`, { method: 'PUT', body: JSON.stringify(payload) })
				: await api('/api/users', { method: 'POST', body: JSON.stringify(payload) });

			if (!res.ok) {
				const body = await res.json().catch(() => ({}));
				error = body.error ?? 'Gagal menyimpan';
				return;
			}
			formOpen = false;
			await load();
		} finally {
			saving = false;
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		error = '';
		deleting = true;
		try {
			const res = await api(`/api/users/${deleteTarget.id}`, { method: 'DELETE' });
			if (!res.ok) {
				const body = await res.json().catch(() => ({}));
				error = body.error ?? 'Gagal menghapus';
				return;
			}
			deleteOpen = false;
			deleteTarget = null;
			await load();
		} finally {
			deleting = false;
		}
	}

	onMount(load);
</script>

<section class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-xl font-display font-semibold text-ink">Daftar pengguna</h2>
		<button type="button" class="ed-btn-primary min-h-10 px-4 text-sm gap-2" onclick={startCreate}>
			<i class="fa-solid fa-plus" aria-hidden="true"></i>
			<span>Tambah pengguna</span>
		</button>
	</div>

	{#if error}
		<p class="ed-alert-error" role="alert">{error}</p>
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
				{#if loading}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Memuat…</td></tr>
				{:else if users.length === 0}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Belum ada pengguna.</td></tr>
				{:else}
					{#each users as u (u.id)}
						<tr class="border-b border-rule/60 last:border-0">
							<td class="px-4 py-3 num text-muted">{u.id}</td>
							<td class="px-4 py-3 text-ink">{u.name}</td>
							<td class="px-4 py-3 text-ink-2">{u.email}</td>
							<td class="px-4 py-3"><span class="ed-tag">{u.role}</span></td>
							<td class="px-4 py-3">
								<div class="flex justify-end gap-2">
									<button
										type="button"
										class="ed-btn-secondary min-h-9 px-3 text-xs gap-1.5"
										onclick={() => startEdit(u)}
									>
										<i class="fa-solid fa-pen" aria-hidden="true"></i>
										<span>Ubah</span>
									</button>
									<button
										type="button"
										class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
										onclick={() => {
										deleteTarget = u;
										deleteOpen = true;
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

<Modal bind:open={formOpen} title={editing ? 'Ubah pengguna' : 'Pengguna baru'}>
	<form onsubmit={save} class="space-y-4">
		<div class="grid gap-4 sm:grid-cols-2">
			<label class="block">
				<span class="ed-label text-xs text-muted">Nama</span>
				<input bind:value={form.name} required class="ed-input w-full mt-1" />
			</label>
			<label class="block">
				<span class="ed-label text-xs text-muted">Email</span>
				<input type="email" bind:value={form.email} required class="ed-input w-full mt-1" />
			</label>
			<label class="block">
				<span class="ed-label text-xs text-muted">
					Kata sandi {editing ? '(kosongkan bila tetap)' : ''}
				</span>
				<input
					type="password"
					bind:value={form.password}
					required={!editing}
					class="ed-input w-full mt-1"
				/>
			</label>
			<div class="block">
				<span class="ed-label text-xs text-muted">Peran</span>
				<div class="mt-1">
					<Select
						bind:value={form.role}
						label="Peran"
						options={[
							{ value: 'admin', label: 'admin' },
							{ value: 'editor', label: 'editor' },
						]}
					/>
				</div>
			</div>
		</div>
		<div class="flex flex-wrap justify-end gap-2 pt-1">
			<button
				type="button"
				class="ed-btn-secondary min-h-10 px-4 text-sm gap-2"
				onclick={() => (formOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button type="submit" class="ed-btn-primary min-h-10 px-4 text-sm gap-2" disabled={saving}>
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i>
				<span>{saving ? 'Menyimpan…' : 'Simpan'}</span>
			</button>
		</div>
	</form>
</Modal>

<Modal bind:open={deleteOpen} title="Hapus pengguna">
	{#if deleteTarget}
		<p class="text-sm text-ink-2">
			Hapus <strong class="text-ink">{deleteTarget.name}</strong> ({deleteTarget.email})? Tindakan ini
			dapat dibatalkan hanya lewat pemulihan basis data.
		</p>
	{/if}
	<div class="flex flex-wrap justify-end gap-2">
		<button
			type="button"
			class="ed-btn-secondary min-h-10 px-4 text-sm gap-2"
			onclick={() => (deleteOpen = false)}
		>
			<i class="fa-solid fa-xmark" aria-hidden="true"></i>
			<span>Batal</span>
		</button>
		<button
			type="button"
			class="ed-btn-danger min-h-10 px-4 text-sm gap-2"
			onclick={confirmDelete}
			disabled={deleting}
		>
			<i class="fa-solid fa-trash" aria-hidden="true"></i>
			<span>{deleting ? 'Menghapus…' : 'Hapus'}</span>
		</button>
	</div>
</Modal>
