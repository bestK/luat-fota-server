import { ref } from 'vue';

const token = ref(localStorage.getItem('admin_token') || '');

export function useApi() {
    const error = ref(null);
    const loading = ref(false);

    const setToken = (newToken) => {
        token.value = newToken;
        if (newToken) {
            localStorage.setItem('admin_token', newToken);
        } else {
            localStorage.removeItem('admin_token');
        }
    };

    const api = async (path, options = {}) => {
        error.value = null;
        loading.value = true;
        const headers = { ...(options.headers || {}) };
        if (token.value) {
            headers['Authorization'] = `Bearer ${token.value}`;
        }

        try {
            const response = await fetch(path, { ...options, headers });
            const data = await response.json().catch(() => null);

            if (response.status === 401) {
                setToken('');
                throw new Error('unauthorized');
            }

            if (!response.ok) {
                throw new Error((data && data.msg) || response.statusText);
            }

            return data;
        } catch (e) {
            error.value = e.message;
            throw e;
        } finally {
            loading.value = false;
        }
    };

    return {
        token,
        setToken,
        api,
        loading,
        error
    };
}
