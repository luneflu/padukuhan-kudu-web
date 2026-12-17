<script lang="ts">
	import { onMount } from 'svelte';
	import { navigate } from 'astro:transitions/client';

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let loading = $state(false);

	onMount(async () => {
		const res = await fetch('/api/auth/me', { credentials: 'include' });
		if (res.ok) navigate('/admin/users');
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		loading = true;
		try {
			const res = await fetch('/api/auth/login', {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ email, password }),
			});
			if (!res.ok) {
				const body = await res.json().catch(() => ({}));
				error = body.error ?? 'Gagal masuk';
				return;
			}
			await navigate('/admin/users');
		} finally {
			loading = false;
		}
	}
</script>

<form onsubmit={submit} class="space-y-4">
	{#if error}
		<p class="ed-alert-error" role="alert">{error}</p>
	{/if}
	<label class="block">
		<span class="ed-label text-xs text-muted">Email</span>
		<input
			type="email"
			bind:value={email}
			required
			autocomplete="username"
			class="ed-input w-full mt-1"
		/>
	</label>
	<label class="block">
		<span class="ed-label text-xs text-muted">Kata sandi</span>
		<input
			type="password"
			bind:value={password}
			required
			autocomplete="current-password"
			class="ed-input w-full mt-1"
		/>
	</label>
	<button type="submit" class="ed-btn-primary w-full gap-2" disabled={loading}>
		<i class="fa-solid fa-arrow-right-to-bracket" aria-hidden="true"></i>
		<span>{loading ? 'Memproses…' : 'Masuk'}</span>
	</button>
</form>
