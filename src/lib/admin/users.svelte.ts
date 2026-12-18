import { api } from '../api';
import type { User } from '../types';

/** State + rules for the admin users table. No markup. */
export class UsersTable {
	users = $state<User[]>([]);
	loading = $state(true);
	error = $state('');

	formOpen = $state(false);
	editing = $state<User | null>(null);
	form = $state({ name: '', email: '', password: '', role: 'admin' });
	saving = $state(false);

	deleteTarget = $state<User | null>(null);
	deleteOpen = $state(false);
	deleting = $state(false);

	async load() {
		this.loading = true;
		this.error = '';
		try {
			const res = await api<{ data: User[] }>('/api/users', {
				auth: true,
				fallback: 'Gagal memuat pengguna.',
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.users = res.data?.data ?? [];
		} finally {
			this.loading = false;
		}
	}

	create() {
		this.editing = null;
		this.form = { name: '', email: '', password: '', role: 'admin' };
		this.formOpen = true;
	}

	edit(u: User) {
		this.editing = u;
		this.form = { name: u.name, email: u.email, password: '', role: u.role };
		this.formOpen = true;
	}

	async save(event: SubmitEvent) {
		event.preventDefault();
		this.error = '';
		this.saving = true;
		try {
			const payload: Record<string, unknown> = { ...this.form };
			// Blank password on edit means "keep the current one".
			if (this.editing && !this.form.password) delete payload.password;

			const res = this.editing
				? await api(`/api/users/${this.editing.id}`, {
						method: 'PUT',
						body: JSON.stringify(payload),
						auth: true,
					})
				: await api('/api/users', { method: 'POST', body: JSON.stringify(payload), auth: true });

			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.formOpen = false;
			await this.load();
		} finally {
			this.saving = false;
		}
	}

	confirmDelete(u: User) {
		this.deleteTarget = u;
		this.deleteOpen = true;
	}

	async remove() {
		if (!this.deleteTarget) return;
		this.error = '';
		this.deleting = true;
		try {
			const res = await api(`/api/users/${this.deleteTarget.id}`, { method: 'DELETE', auth: true });
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.deleteOpen = false;
			this.deleteTarget = null;
			await this.load();
		} finally {
			this.deleting = false;
		}
	}
}
