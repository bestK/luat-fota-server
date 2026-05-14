<template>
    <DataTable :columns="columns" :data="items" row-key="name">
        <!-- Asset Name -->
        <template #col-name="{ row }">
            <div class="flex items-center gap-4 min-w-0">
                <div
                    class="p-2 rounded-lg bg-surface border border-border text-text-muted group-hover:text-primary group-hover:border-primary/20 transition-all shadow-sm shrink-0"
                >
                    <FileDigit size="16" />
                </div>
                <button
                    @click="copyText(row.name)"
                    class="text-[13px] font-mono font-medium text-white truncate hover:text-blue transition-colors text-left"
                    title="Click to copy filename"
                >
                    {{ row.name }}
                </button>
            </div>
        </template>

        <!-- Status -->
        <template #col-status="{ row }">
            <span
                class="inline-flex items-center gap-1.5 px-2 py-1 rounded-full text-[10px] font-bold uppercase tracking-wider border transition-colors"
                :class="
                    isReferenced(row.name)
                        ? 'bg-success/10 text-success border-success/20'
                        : 'bg-warning/10 text-warning border-warning/20'
                "
            >
                <div v-if="isReferenced(row.name)" class="w-1.5 h-1.5 rounded-full bg-success"></div>
                <AlertCircle v-else size="10" />
                {{ isReferenced(row.name) ? 'Linked' : 'Orphaned' }}
            </span>
        </template>

        <!-- Size -->
        <template #col-size="{ value }">
            <span
                class="text-[12px] text-text-secondary font-mono tabular-nums bg-white/5 px-2 py-1 rounded border border-white/5"
            >
                {{ formatSize(value) }}
            </span>
        </template>

        <!-- Linked Release -->
        <template #col-release="{ row }">
            <div class="flex items-center gap-2 min-w-0">
                <Layers size="12" class="text-text-muted shrink-0" />
                <span class="text-[12px] text-text-secondary truncate font-medium">
                    {{ getRefLabel(row.name) }}
                </span>
            </div>
        </template>

        <!-- Upload Date -->
        <template #col-updated_at>
            <div class="flex flex-col">
                <span class="text-[12px] text-text-secondary font-medium tracking-tight">May 13, 2026</span>
                <span class="text-[10px] text-text-muted font-mono mt-0.5 uppercase tabular-nums">16:40:22</span>
            </div>
        </template>

        <!-- Actions -->
        <template #col-actions="{ row }">
            <div
                class="flex items-center justify-end gap-1 opacity-0 group-hover:opacity-100 transition-all translate-x-2 group-hover:translate-x-0"
            >
                <button
                    @click="$emit('delete', row.name)"
                    class="p-2 rounded-lg hover:bg-danger/5 text-text-muted hover:text-danger transition-all"
                    title="Delete Asset"
                >
                    <Trash2 size="14" />
                </button>
            </div>
        </template>

        <template #footer>
            <div class="flex items-center gap-4 text-[10px] text-text-muted font-bold uppercase tracking-widest">
                <div class="flex items-center gap-1.5">
                    <div class="w-1.5 h-1.5 rounded-full bg-success"></div>
                    Asset Linked
                </div>
                <div class="flex items-center gap-1.5">
                    <AlertCircle size="10" class="text-warning" /> Asset Orphaned
                </div>
            </div>
            <div class="text-[10px] text-text-muted font-mono uppercase tracking-tighter">
                Total {{ items.length }} Files Stored
            </div>
        </template>
    </DataTable>
</template>

<script setup>
import { AlertCircle, FileDigit, Layers, Trash2 } from 'lucide-vue-next';
import { inject } from 'vue';
import { toast } from '../lib/toast';
import DataTable from './ui/DataTable.vue';

const props = defineProps({
    items: Array,
    isReferenced: Function
});

const firmwares = inject('firmwares', { value: [] });

const columns = [
    { key: 'name', label: 'Binary Asset Name', width: '35%' },
    { key: 'status', label: 'Reference Status', width: '12%', align: 'center' },
    { key: 'size', label: 'Storage Size', width: '12%', align: 'center' },
    { key: 'release', label: 'Linked Release', width: '15%' },
    { key: 'updated_at', label: 'Upload Date', width: '18%' },
    { key: 'actions', label: '', width: '8%', align: 'right' }
];

const getRefLabel = name => {
    const list = (firmwares.value || []).filter(fw => fw.filename === name);
    if (!list.length) return '—';
    if (list.length === 1) return `${list[0].project_key} v${list[0].app_version}`;
    return `${list.length} active releases`;
};

defineEmits(['delete']);

const formatSize = b => {
    if (!b) return '0 B';
    if (b < 1024) return b + ' B';
    if (b < 1048576) return (b / 1024).toFixed(1) + ' KB';
    return (b / 1048576).toFixed(1) + ' MB';
};

const copyText = async v => {
    if (!v) return;
    try {
        await navigator.clipboard.writeText(v);
        toast.success('Copy to clipboard');
    } catch {
        toast.error('Failed to copy');
    }
};
</script>
