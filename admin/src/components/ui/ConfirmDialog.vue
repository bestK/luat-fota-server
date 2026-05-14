<template>
    <AdminDialog
        :open="open"
        :title="title"
        :description="description"
        :close-on-overlay="!loading"
        @update:open="v => !loading && emit('update:open', v)"
    >
        <div class="flex flex-col gap-6">
            <div v-if="detail" class="p-4 bg-background border border-border rounded-xl flex items-start gap-3">
                <div class="p-2 rounded-lg bg-surface-hover border border-border text-text-muted">
                    <Info size="16" />
                </div>
                <div class="min-w-0">
                    <div class="text-[11px] font-bold text-text-muted uppercase tracking-wider mb-1">相关详情</div>
                    <div class="font-mono text-[13px] text-text-secondary break-all leading-relaxed">{{ detail }}</div>
                </div>
            </div>

            <div class="flex justify-end gap-3 pt-2">
                <button
                    type="button"
                    class="ctrl-btn-secondary px-6"
                    :disabled="loading"
                    @click="emit('update:open', false)"
                >
                    取消
                </button>
                <button
                    type="button"
                    class="ctrl-btn-primary px-8"
                    :class="danger && 'bg-danger text-white hover:bg-danger/90'"
                    :disabled="loading"
                    @click="emit('confirm')"
                >
                    <RefreshCw v-if="loading" size="16" class="animate-spin" />
                    <span v-else>{{ confirmText }}</span>
                </button>
            </div>
        </div>
    </AdminDialog>
</template>

<script setup>
import { Info, RefreshCw } from 'lucide-vue-next';
import AdminDialog from './AdminDialog.vue';

defineProps({
    open: { type: Boolean, default: false },
    title: { type: String, default: '确认' },
    description: { type: String, default: '' },
    detail: { type: String, default: '' },
    confirmText: { type: String, default: '确认' },
    loading: { type: Boolean, default: false },
    danger: { type: Boolean, default: false }
});
const emit = defineEmits(['update:open', 'confirm']);
</script>
