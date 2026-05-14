<template>
    <div class="grid grid-cols-4 max-md:grid-cols-2 gap-4">
        <div v-for="stat in stats" :key="stat.label" class="stat-card group">
            <div class="flex items-center gap-3">
                <div
                    class="p-2 rounded-lg bg-surface-hover border border-border group-hover:border-border-hover transition-colors shrink-0"
                >
                    <component
                        :is="stat.icon"
                        size="16"
                        class="text-text-secondary group-hover:text-text transition-colors"
                    />
                </div>
                <div class="min-w-0">
                    <div class="stat-label mb-0.5">{{ stat.label }}</div>
                    <div class="stat-value">{{ stat.value }}</div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
defineProps({
    stats: Array
});
</script>

<style scoped>
.stat-card {
    padding: 14px 16px;
    background: var(--color-surface);
    border-radius: 12px;
    border: 1px solid var(--color-border);
    transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.stat-card:hover {
    border-color: var(--color-border-hover);
    background: var(--color-surface-hover);
    transform: translateY(-1px);
}
.stat-value {
    font-size: 20px;
    font-weight: 600;
    font-family: 'Geist Mono', 'JetBrains Mono', monospace;
    letter-spacing: -0.02em;
    line-height: 1.2;
}
.stat-label {
    font-size: 11px;
    color: var(--color-text-muted);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
}
</style>
