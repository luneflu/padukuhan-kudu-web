<script lang="ts">
	import { navigate } from 'astro:transitions/client';
	import { api } from '../../lib/api';

	let loading = $state(false);

	async function logout() {
		loading = true;
		try {
			sessionStorage.removeItem('admin-me');
		} catch {}
		await api('/api/auth/logout', { method: 'POST' });
		await navigate('/admin/login');
	}
</script>

<button
	type="button"
	class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
	onclick={logout}
	disabled={loading}
>
	<i class="fa-solid fa-arrow-right-from-bracket" aria-hidden="true"></i>
	<span>{loading ? 'Keluar…' : 'Keluar'}</span>
</button>
