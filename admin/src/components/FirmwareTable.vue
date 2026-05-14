<template>
    <DataTable :columns="columns" :data="items" row-key="id">
        <!-- Project & Platform -->
        <template #col-project_key="{ row }">
            <div class="flex items-start gap-4">
                <div
                    class="mt-1 p-2 rounded-lg bg-surface border border-border text-text-muted group-hover:text-white group-hover:border-white/20 transition-all shadow-sm"
                >
                    <Box size="16" />
                </div>
                <div class="min-w-0">
                    <div
                        class="text-[14px] font-bold text-white tracking-tight truncate group-hover:text-primary transition-colors"
                    >
                        {{ row.project_key }}
                    </div>
                    <div class="flex items-center gap-2 mt-1">
                        <span
                            class="text-[10px] font-bold px-1.5 py-0.5 rounded bg-white/5 text-text-muted border border-white/5 uppercase tracking-wider"
                            >{{ row.core_name }}</span
                        >
                        <span class="text-[10px] font-mono text-text-muted/60 uppercase"
                            >Core V{{ row.core_version }}</span
                        >
                    </div>
                </div>
            </div>
        </template>

        <!-- Version -->
        <template #col-app_version="{ row }">
            <span
                class="px-2.5 py-0.5 rounded-md bg-blue/10 text-blue border border-blue/20 text-[11px] font-bold font-mono shadow-sm"
            >
                {{ row.app_version }}
            </span>
        </template>

        <!-- Distribution -->
        <template #col-distribution="{ row }">
            <div
                v-if="hasAllowedImeis(row)"
                class="inline-flex items-center gap-1.5 px-2 py-1 rounded-full bg-warning/10 text-warning text-[10px] font-bold uppercase tracking-wider border border-warning/20"
            >
                <Users size="10" /> Beta
            </div>
            <div
                v-else
                class="inline-flex items-center gap-1.5 px-2 py-1 rounded-full bg-success/10 text-success text-[10px] font-bold uppercase tracking-wider border border-success/20"
            >
                <div class="w-1 h-1 rounded-full bg-success animate-pulse"></div>
                Active
            </div>
        </template>

        <!-- Storage Size -->
        <template #col-size>
            <span class="font-mono text-[12px] text-text-secondary tabular-nums">420.5 KB</span>
        </template>

        <!-- Adoption -->
        <template #col-adoption="{ row }">
            <div class="flex flex-col gap-1.5 max-w-[140px]">
                <div class="flex items-center justify-between text-[10px] font-bold font-mono">
                    <span class="text-text-muted uppercase tracking-tight">Devices</span>
                    <span class="text-text-secondary">{{
                        hasAllowedImeis(row) ? row.allowed_imeis.length : 'All'
                    }}</span>
                </div>
                <div class="w-full bg-white/5 h-1.5 rounded-full overflow-hidden border border-white/5 shadow-inner">
                    <div
                        class="h-full transition-all duration-1000 ease-out shadow-[0_0_8px_rgba(59,130,246,0.5)]"
                        :class="hasAllowedImeis(row) ? 'bg-warning w-[30%]' : 'bg-blue w-[85%]'"
                    ></div>
                </div>
            </div>
        </template>

        <!-- Last Modified -->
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
                    @click="$emit('edit', row)"
                    class="p-2 rounded-lg hover:bg-white/5 text-text-muted hover:text-white transition-all"
                    title="Edit Configuration"
                >
                    <Edit2 size="14" />
                </button>
                <button
                    @click="$emit('delete', row)"
                    class="p-2 rounded-lg hover:bg-danger/5 text-text-muted hover:text-danger transition-all"
                    title="Delete Release"
                >
                    <Trash2 size="14" />
                </button>
            </div>
        </template>

        <template #footer>
            <div
                class="flex items-center gap-4 text-[10px] text-text-muted font-bold uppercase tracking-widest text-center"
            >
                <div class="flex items-center gap-1.5">
                    <div class="w-1.5 h-1.5 rounded-full bg-success"></div>
                    Global Release
                </div>
                <div class="flex items-center gap-1.5">
                    <div class="w-1.5 h-1.5 rounded-full bg-warning"></div>
                    Restricted Release
                </div>
            </div>
            <div class="text-[10px] text-text-muted font-mono uppercase tracking-tighter">
                Total {{ items.length }} Records
            </div>
        </template>
    </DataTable>
</template>

<script setup>
import { Box, Edit2, Trash2, Users } from 'lucide-vue-next';
import DataTable from './ui/DataTable.vue';

defineProps({
    items: Array,
    search: String
});

defineEmits(['edit', 'delete']);

const columns = [
    { key: 'project_key', label: 'Firmware & Platform', width: '25%' },
    { key: 'app_version', label: 'Version', width: '12%', align: 'center' },
    { key: 'distribution', label: 'Distribution', width: '12%', align: 'center' },
    { key: 'size', label: 'Storage Size', width: '12%', align: 'center' },
    { key: 'adoption', label: 'Device Adoption', width: '18%' },
    { key: 'updated_at', label: 'Last Modified', width: '16%' },
    { key: 'actions', label: '', width: '8%', align: 'right' }
];

const hasAllowedImeis = fw => Array.isArray(fw?.allowed_imeis) && fw.allowed_imeis.filter(Boolean).length > 0;
</script>
