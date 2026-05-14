<template>
    <ToastProvider>
        <ToastRoot
            v-for="item in toasts"
            :key="item.id"
            :duration="item.duration"
            class="pointer-events-auto grid grid-cols-[auto_1fr_auto] gap-3 items-start p-4 border rounded-lg shadow-2xl"
            :class="toastClass(item.type)"
            @update:open="val => { if (!val) dismissToast(item.id) }"
        >
            <span class="w-5 h-5 grid place-items-center rounded-full text-xs font-bold" :class="iconClass(item.type)">{{ iconFor(item.type) }}</span>
            <div class="min-w-0">
                <ToastTitle v-if="item.title" class="text-[13px] font-medium leading-tight text-[#ededed]">{{ item.title }}</ToastTitle>
                <ToastDescription v-if="item.message" class="mt-0.5 text-[#a1a1a1] text-[12px] leading-snug break-all">{{ item.message }}</ToastDescription>
            </div>
            <ToastClose class="w-6 h-6 grid place-items-center rounded bg-transparent text-[#666] hover:bg-[#1f1f1f] hover:text-[#ededed] cursor-pointer border-0 text-base leading-none transition-colors" aria-label="关闭">
                <svg width="12" height="12" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M1 1l12 12M13 1L1 13"/></svg>
            </ToastClose>
        </ToastRoot>
        <ToastViewport class="fixed top-4 right-4 z-200 w-[min(360px,calc(100vw-32px))] grid gap-2 pointer-events-none" />
    </ToastProvider>
</template>

<script setup>
import { ToastClose, ToastDescription, ToastProvider, ToastRoot, ToastTitle, ToastViewport } from 'radix-vue';
import { dismissToast, toasts } from '../../lib/toast';

function iconFor(type) {
    if (type === 'success') return '✓';
    if (type === 'error') return '!';
    return 'i';
}

function iconClass(type) {
    if (type === 'success') return 'bg-[#45a557]/20 text-[#45a557]';
    if (type === 'error') return 'bg-[#e5484d]/20 text-[#e5484d]';
    return 'bg-[#333]/50 text-[#a1a1a1]';
}

function toastClass(type) {
    if (type === 'success') return 'border-[#1f3d2a] bg-[#0a0a0a]/95';
    if (type === 'error') return 'border-[#3d1f1f] bg-[#0a0a0a]/95';
    return 'border-[#1f1f1f] bg-[#0a0a0a]/95';
}
</script>
