<script lang="ts">
	import { onMount } from 'svelte';

	let totalUsers = $state<number | null>(null);
	let error = $state('');

	onMount(async () => {
		const res = await fetch('/api/users', { credentials: 'include' });
		if (res.status === 401) {
			window.location.href = '/admin/login';
			return;
		}
		if (!res.ok) {
			error = 'Gagal memuat data';
			return;
		}
		const body = await res.json();
		totalUsers = body.data?.length ?? 0;
	});
</script>

{#if error}
	<p class="ed-alert-error" role="alert">{error}</p>
{/if}

<div class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
	<div class="ed-well p-5 space-y-1">
		<p class="ed-label text-xs text-muted">Total pengguna</p>
		<p class="text-3xl font-display font-semibold text-ink num">{totalUsers ?? '—'}</p>
		<p class="text-sm text-ink-2">Akun aktif di panel admin.</p>
	</div>
	<a href="/admin/users" class="ed-well block p-5 space-y-1 no-underline hover:border-accent transition-colors">
		<p class="ed-label text-xs text-muted">Kelola pengguna</p>
		<p class="text-base text-ink">Tambah, ubah, atau hapus akun</p>
	</a>
	<a href="/" class="ed-well block p-5 space-y-1 no-underline hover:border-accent transition-colors">
		<p class="ed-label text-xs text-muted">Situs publik</p>
		<p class="text-base text-ink">Lihat halaman beranda</p>
	</a>
</div>
