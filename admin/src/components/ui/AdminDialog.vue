<template>
    <Teleport to="body">
        <Transition name="dialog">
            <div
                v-if="open"
                class="fixed inset-0 z-[100] flex items-center justify-center p-4 sm:p-6"
                @keydown.escape="emit('update:open', false)"
            >
                <!-- Overlay -->
                <div
                    class="fixed inset-0 bg-black/60 backdrop-blur-sm transition-opacity"
                    aria-hidden="true"
                    @click="closeOnOverlay && emit('update:open', false)"
                ></div>

                <!-- Content -->
                <div
                    role="dialog"
                    aria-modal="true"
                    :aria-label="title"
                    class="dialog-content relative w-full max-w-[480px] max-h-[90vh] flex flex-col bg-surface border border-border rounded-2xl shadow-2xl overflow-hidden"
                >
                    <!-- Header -->
                    <div class="px-6 py-5 border-b border-border/50">
                        <div class="flex items-center justify-between">
                            <div>
                                <h2 class="text-[17px] font-bold text-text tracking-tight">{{ title }}</h2>
                                <p v-if="description" class="text-[13px] text-text-secondary mt-1 font-medium">
                                    {{ description }}
                                </p>
                            </div>
                            <button
                                v-if="showClose"
                                type="button"
                                class="w-8 h-8 flex items-center justify-center text-text-muted hover:text-text hover:bg-surface-hover rounded-lg transition-all border-0 bg-transparent cursor-pointer"
                                @click="emit('update:open', false)"
                                aria-label="关闭"
                            >
                                <X size="18" />
                            </button>
                        </div>
                    </div>

                    <!-- Body -->
                    <div class="flex-1 overflow-y-auto custom-scrollbar px-6 py-6">
                        <slot />
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<script setup>
import { X } from 'lucide-vue-next';

defineProps({
    open: { type: Boolean, default: false },
    title: { type: String, required: true },
    description: { type: String, default: '' },
    showClose: { type: Boolean, default: true },
    closeOnOverlay: { type: Boolean, default: true }
});
const emit = defineEmits(['update:open']);
</script>

<style scoped>
.dialog-enter-active,
.dialog-leave-active {
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.dialog-enter-from,
.dialog-leave-to {
    opacity: 0;
}

.dialog-enter-active .dialog-content {
    animation: dialog-zoom-in 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.dialog-leave-active .dialog-content {
    animation: dialog-zoom-out 0.2s cubic-bezier(0.4, 0, 1, 1);
}

@keyframes dialog-zoom-in {
    from {
        opacity: 0;
        transform: scale(0.95) translateY(10px);
    }
    to {
        opacity: 1;
        transform: scale(1) translateY(0);
    }
}
@keyframes dialog-zoom-out {
    from {
        opacity: 1;
        transform: scale(1);
    }
    to {
        opacity: 0;
        transform: scale(0.95);
    }
}

.custom-scrollbar::-webkit-scrollbar {
    width: 4px;
}
.custom-scrollbar::-webkit-scrollbar-track {
    background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
    background: var(--color-border);
    border-radius: 10px;
}
</style>
