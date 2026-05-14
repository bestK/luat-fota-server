<template>
    <div class="upload-widget" :class="{ disabled }">
        <div
            v-if="!modelValue"
            class="upload-dropzone"
            :class="{ active: dragActive }"
            @click="triggerPicker"
            @dragenter.prevent="setDragActive(true)"
            @dragover.prevent="setDragActive(true)"
            @dragleave.prevent="setDragActive(false)"
            @drop.prevent="onDrop"
        >
            <input ref="fileInput" class="hidden-input" type="file" :disabled="disabled" @change="onFileSelected" />
            <div class="file-icon" aria-hidden="true">
                <span>+</span>
            </div>
            <p>
                拖拽文件到此处或 <span>点击选择</span>
            </p>
        </div>

        <div v-if="modelValue" class="file-selected">
            <div class="file-type" aria-hidden="true">
                <span>{{ fileExtension }}</span>
            </div>
            <strong :title="modelValue.name">{{ modelValue.name }}</strong>
            <p>{{ formatSize(modelValue.size) }}{{ statusText ? ' · ' + statusText : '' }}</p>
            <button type="button" class="clear-btn" :disabled="disabled" @click="clearSelection">&times;</button>
        </div>
    </div>
</template>

<script setup>
import { computed, ref } from 'vue';

const props = defineProps({
    modelValue: {
        type: File,
        default: null
    },
    disabled: {
        type: Boolean,
        default: false
    },
    status: {
        type: String,
        default: ''
    },
    title: {
        type: String,
        default: '拖拽文件到这里'
    },
    description: {
        type: String,
        default: '也可以点击此区域手动选择'
    }
});

const emit = defineEmits(['update:modelValue']);
const fileInput = ref(null);
const dragActive = ref(false);

const fileExtension = computed(() => {
    const name = props.modelValue?.name || '';
    const ext = name.includes('.') ? name.split('.').pop() : 'FILE';
    return String(ext || 'FILE').slice(0, 4).toUpperCase();
});

const statusText = computed(() => props.status || '已选择');

function triggerPicker() {
    if (!props.disabled) fileInput.value?.click();
}

function setDragActive(value) {
    if (!props.disabled) dragActive.value = value;
}

function clearSelection() {
    emit('update:modelValue', null);
    dragActive.value = false;
    if (fileInput.value) fileInput.value.value = '';
}

function onFileSelected(event) {
    emit('update:modelValue', event.target.files?.[0] || null);
    dragActive.value = false;
}

function onDrop(event) {
    if (props.disabled) return;
    emit('update:modelValue', event.dataTransfer.files?.[0] || null);
    dragActive.value = false;
    if (fileInput.value) fileInput.value.value = '';
}

function formatSize(value) {
    const size = Number(value) || 0;
    if (size < 1024) return `${size} B`;
    if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
    return `${(size / 1024 / 1024).toFixed(1)} MB`;
}
</script>

<style scoped>
.upload-widget {
    display: grid;
    gap: 18px;
}
.upload-widget.disabled {
    opacity: 0.72;
}
.upload-dropzone {
    min-height: 154px;
    display: grid;
    place-items: center;
    gap: 14px;
    padding: 24px;
    border: 1px dashed #4b5563;
    border-radius: 12px;
    background: rgba(9, 9, 11, 0.72);
    cursor: pointer;
    text-align: center;
    transition: border-color 0.2s, background 0.2s, box-shadow 0.2s;
}
.upload-dropzone:hover:not(.selected),
.upload-dropzone.active {
    border-color: #a1a1aa;
    background: rgba(255, 255, 255, 0.04);
    box-shadow: 0 0 0 4px rgba(255, 255, 255, 0.04);
}
.upload-dropzone.selected {
    border-color: #ffffff;
    border-style: solid;
    background: rgba(255, 255, 255, 0.06);
    box-shadow: 0 0 0 4px rgba(255, 255, 255, 0.05);
}
.hidden-input {
    display: none;
}
.file-icon {
    position: relative;
    width: 46px;
    height: 56px;
    border: 1px solid #52525b;
    border-radius: 4px;
    color: #a1a1aa;
    transition: border-color 0.2s, color 0.2s;
}
.upload-dropzone.selected .file-icon {
    border-color: #ffffff;
    color: #ffffff;
}
.file-icon::before {
    content: '';
    position: absolute;
    top: -1px;
    right: -1px;
    width: 16px;
    height: 16px;
    border-left: 1px solid #94a3b8;
    border-bottom: 1px solid #94a3b8;
    background: #09090b;
    clip-path: polygon(0 0, 100% 100%, 0 100%);
}
.file-icon span {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    font-size: 28px;
    font-weight: 300;
}
.upload-dropzone p {
    margin: 0;
    color: #a1a1aa;
    font-size: 13px;
}
.upload-dropzone p span {
    color: #e4e4e7;
    text-decoration: underline;
    text-underline-offset: 2px;
}
.file-selected {
    position: relative;
    min-height: 154px;
    display: grid;
    place-items: center;
    gap: 8px;
    padding: 24px;
    border: 1px dashed #4b5563;
    border-radius: 12px;
    background: rgba(9, 9, 11, 0.72);
    text-align: center;
}
.file-selected .file-type {
    width: 38px;
    height: 48px;
    display: grid;
    place-items: end center;
    padding-bottom: 7px;
    border: 1px solid #a1a1aa;
    border-radius: 4px;
    color: #ffffff;
    font-size: 9px;
    font-weight: 800;
}
.file-selected strong {
    display: block;
    max-width: 100%;
    overflow: hidden;
    color: #f4f4f5;
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
}
.file-selected p {
    margin: 0;
    color: #a1a1aa;
    font-size: 12px;
}
.clear-btn {
    position: absolute;
    top: 10px;
    right: 10px;
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border: 1px solid #3f3f46;
    border-radius: 6px;
    background: transparent;
    color: #a1a1aa;
    font-size: 18px;
    line-height: 1;
    cursor: pointer;
    transition: border-color 0.15s, color 0.15s;
}
.clear-btn:hover {
    border-color: #71717a;
    color: #ffffff;
}
button:disabled {
    opacity: 0.45;
    cursor: not-allowed;
}
</style>