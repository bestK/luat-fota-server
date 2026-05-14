import { ref } from 'vue';

const DEFAULT_DURATION = 3600;
let nextId = 1;

export const toasts = ref([]);

export function dismissToast(id) {
    toasts.value = toasts.value.filter(t => t.id !== id);
}

function showToast(options) {
    const id = nextId++;
    const toast = {
        id,
        type: options.type || 'info',
        title: options.title || '',
        message: options.message || '',
        duration: options.duration ?? DEFAULT_DURATION
    };

    toasts.value = [...toasts.value, toast];
    if (toast.duration > 0) {
        window.setTimeout(() => dismissToast(id), toast.duration);
    }
    return id;
}

export const toast = {
    show: showToast,
    success(title, message, options = {}) {
        return showToast({ ...options, type: 'success', title, message });
    },
    error(title, message, options = {}) {
        return showToast({ ...options, type: 'error', title, message, duration: options.duration ?? 5200 });
    },
    info(title, message, options = {}) {
        return showToast({ ...options, type: 'info', title, message });
    }
};
