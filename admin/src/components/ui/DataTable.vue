<template>
    <div class="flex flex-col h-full overflow-hidden">
        <div class="overflow-x-auto flex-1 custom-scrollbar">
            <table class="w-full text-left border-collapse table-fixed min-w-[1000px]">
                <thead class="sticky top-0 bg-[#0d0d0f] z-10">
                    <tr class="border-b border-border/50">
                        <th
                            v-for="col in columns"
                            :key="col.key"
                            :style="{ width: col.width }"
                            class="px-6 py-3.5 text-[11px] font-bold text-text-muted/80 uppercase tracking-wider"
                            :class="[col.align === 'center' ? 'text-center' : 'text-left']"
                        >
                            {{ col.label }}
                        </th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-white/[0.02]">
                    <tr
                        v-for="(row, index) in data"
                        :key="rowKey ? row[rowKey] : index"
                        class="group hover:bg-white/[0.015] transition-all duration-200"
                    >
                        <td
                            v-for="col in columns"
                            :key="col.key"
                            class="px-6 py-4"
                            :class="col.align === 'center' ? 'text-center' : 'text-left'"
                        >
                            <slot :name="`col-${col.key}`" :row="row" :value="row[col.key]">
                                <span class="text-[13px] text-text-secondary font-medium">{{ row[col.key] }}</span>
                            </slot>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>

        <!-- Footer / Pagination Slot -->
        <div
            v-if="$slots.footer"
            class="h-11 border-t border-border/50 bg-[#0d0d0f]/80 px-6 flex items-center justify-between shrink-0 z-20"
        >
            <slot name="footer" />
        </div>
    </div>
</template>

<script setup>
defineProps({
    columns: {
        type: Array,
        required: true
        // Array of { key: string, label: string, width?: string, align?: 'left'|'center'|'right' }
    },
    data: {
        type: Array,
        required: true
    },
    rowKey: {
        type: String,
        default: 'id'
    }
});
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
    width: 5px;
    height: 5px;
}
.custom-scrollbar::-webkit-scrollbar-track {
    background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
    background: rgba(255, 255, 255, 0.05);
    border-radius: 10px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
    background: rgba(255, 255, 255, 0.1);
}
</style>
