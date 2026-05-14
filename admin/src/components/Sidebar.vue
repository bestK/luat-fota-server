<template>
    <aside
        class="h-screen sticky top-0 border-r border-border flex flex-col max-md:hidden bg-background/30 backdrop-blur-xl w-[210px] shrink-0"
    >
        <div class="h-[64px] flex items-center px-6 border-b border-border/50">
            <div class="flex items-center gap-3">
                <div
                    class="flex items-center justify-center w-7 h-7 rounded-lg bg-primary text-background shadow-lg shadow-white/10"
                >
                    <Zap size="16" stroke-width="3" />
                </div>
                <span class="text-[15px] font-bold tracking-tight text-text">FOTA</span>
            </div>
        </div>

        <nav class="flex-1 py-6 px-3 space-y-1">
            <button
                v-for="tab in tabs"
                :key="tab.key"
                type="button"
                class="nav-item group"
                :class="activeTab === tab.key && 'nav-item-active'"
                @click="$emit('update:activeTab', tab.key)"
            >
                <component
                    :is="tab.icon"
                    size="15"
                    :stroke-width="activeTab === tab.key ? 2.5 : 2"
                    class="shrink-0 transition-transform group-active:scale-90"
                />
                <span class="flex-1">{{ tab.label }}</span>
                <span
                    v-if="tab.count !== undefined"
                    class="text-[10px] font-bold text-text-muted/60 bg-border/30 px-1.5 py-0.5 rounded-md tabular-nums"
                    >{{ tab.count }}</span
                >
            </button>
        </nav>

        <div class="px-4 py-6 border-t border-border/50 bg-white/[0.01]">
            <div class="flex items-center gap-2 mb-4 px-2">
                <div
                    class="w-1.5 h-1.5 rounded-full"
                    :class="refreshing ? 'bg-blue animate-pulse' : 'bg-success/80 shadow-[0_0_8px_rgba(34,197,94,0.4)]'"
                ></div>
                <div class="text-[10px] text-text-muted font-bold uppercase tracking-widest">{{ statusText }}</div>
            </div>
            <div class="flex flex-col gap-1.5">
                <button type="button" class="sidebar-btn w-full" :disabled="refreshing" @click="$emit('refresh')">
                    <RefreshCw size="13" :class="refreshing && 'animate-spin'" />
                    <span>同步数据</span>
                </button>
                <button
                    type="button"
                    class="sidebar-btn w-full text-text-muted/60 hover:text-danger hover:bg-danger/5 hover:border-danger/20 border-transparent"
                    @click="$emit('logout')"
                >
                    <LogOut size="13" />
                    <span>退出系统</span>
                </button>
            </div>
        </div>
    </aside>
</template>

<script setup>
import { LogOut, RefreshCw, Zap } from 'lucide-vue-next';

defineProps({
    activeTab: String,
    tabs: Array,
    statusText: String,
    refreshing: Boolean
});

defineEmits(['update:activeTab', 'refresh', 'logout']);
</script>

<style scoped>
.nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 38px;
    padding: 0 12px;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--color-text-secondary);
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
    text-align: left;
}
.nav-item:hover {
    color: var(--color-text);
    background: var(--color-surface-hover);
}
.nav-item-active {
    color: var(--color-text);
    background: var(--color-surface-hover);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
}

.sidebar-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    height: 30px;
    padding: 0 8px;
    border: 1px solid var(--color-border);
    border-radius: 6px;
    background: transparent;
    color: var(--color-text-secondary);
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
}
.sidebar-btn:hover:not(:disabled) {
    color: var(--color-text);
    background: var(--color-surface-hover);
    border-color: var(--color-border-hover);
}
.sidebar-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}
</style>
