<template>
    <Teleport to="body">
        <div v-if="visible" class="confirm-mask" @click.self="cancel">
            <div class="confirm-card">
                <div class="confirm-header">
                    <TriangleAlert v-if="variant === 'danger'" :size="20" class="confirm-icon danger" />
                    <Info v-else :size="20" class="confirm-icon primary" />
                    <h3>{{ title }}</h3>
                </div>
                <p v-if="message">{{ message }}</p>
                <div class="confirm-actions">
                    <button type="button" class="confirm-btn cancel" @click="cancel">{{ cancelText }}</button>
                    <button type="button" class="confirm-btn ok" :class="variant" @click="ok">{{ confirmText }}</button>
                </div>
            </div>
        </div>
    </Teleport>
</template>

<script setup>
import { ref } from 'vue';
import { TriangleAlert, Info } from 'lucide-vue-next';

const visible = ref(false);
const title = ref('');
const message = ref('');
const confirmText = ref('确认');
const cancelText = ref('取消');
const variant = ref('danger');

let resolveFn = null;

function open(options = {}) {
    title.value = options.title || '确认操作';
    message.value = options.message || '';
    confirmText.value = options.confirmText || '确认';
    cancelText.value = options.cancelText || '取消';
    variant.value = options.variant || 'danger';
    visible.value = true;
    return new Promise((resolve) => {
        resolveFn = resolve;
    });
}

function ok() {
    visible.value = false;
    resolveFn?.(true);
    resolveFn = null;
}

function cancel() {
    visible.value = false;
    resolveFn?.(false);
    resolveFn = null;
}

defineExpose({ open });
</script>

<style scoped>
.confirm-mask {
    position: fixed;
    inset: 0;
    display: grid;
    place-items: center;
    padding: 24px;
    background: rgba(0, 0, 0, 0.72);
    z-index: 10000;
}
.confirm-card {
    width: min(400px, 100%);
    max-height: calc(100vh - 48px);
    overflow: auto;
    padding: 22px;
    border: 1px solid #27272a;
    border-radius: 14px;
    background: #18181b;
}
.confirm-card h3 {
    margin: 0;
    font-size: 15px;
    color: #f4f4f5;
}
.confirm-header {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 8px;
}
.confirm-icon {
    flex-shrink: 0;
}
.confirm-icon.danger {
    color: #f87171;
}
.confirm-icon.primary {
    color: #a1a1aa;
}
.confirm-card p {
    margin: 0 0 18px;
    color: #a1a1aa;
    font-size: 13px;
    line-height: 1.5;
    white-space: pre-line;
    word-break: break-all;
    overflow-wrap: break-word;
}
.confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
}
.confirm-btn {
    padding: 7px 16px;
    border: 1px solid #3f3f46;
    border-radius: 8px;
    background: transparent;
    color: #d4d4d8;
    font-size: 13px;
    cursor: pointer;
    transition: background 0.15s, border-color 0.15s;
}
.confirm-btn:hover {
    border-color: #52525b;
    background: #27272a;
}
.confirm-btn.ok.danger {
    border-color: rgba(239, 68, 68, 0.5);
    background: rgba(127, 29, 29, 0.5);
    color: #fca5a5;
}
.confirm-btn.ok.danger:hover {
    background: rgba(127, 29, 29, 0.8);
}
.confirm-btn.ok.primary {
    border-color: #52525b;
    background: #ffffff;
    color: #09090b;
}
.confirm-btn.ok.primary:hover {
    background: #e4e4e7;
}
</style>
