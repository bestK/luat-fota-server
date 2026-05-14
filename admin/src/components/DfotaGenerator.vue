<template>
    <section class="max-w-2xl mx-auto">
        <div class="mb-8 text-center">
            <h2 class="text-[20px] font-bold mb-2">生成差分更新包</h2>
            <p class="text-text-muted text-[14px]">上传旧版本和新版本的固件文件来生成差分包</p>
        </div>

        <div class="space-y-4 mb-8">
            <div 
                class="dropzone group" 
                :class="f1 && 'dropzone-active border-success/50 bg-success/5'" 
                @click="$refs.input1.click()" 
                @dragover.prevent 
                @drop.prevent="f1 = $event.dataTransfer.files[0]"
            >
                <input type="file" ref="input1" accept=".bin" @change="f1 = $event.target.files[0]" class="hidden" />
                <div class="flex items-center gap-4 w-full px-4">
                    <div class="w-12 h-12 rounded-xl bg-background border border-border flex items-center justify-center group-hover:border-border-hover transition-colors">
                        <History :class="f1 ? 'text-success' : 'text-text-muted'" size="24" />
                    </div>
                    <div class="flex-1 text-left">
                        <div class="text-[11px] font-bold text-text-muted uppercase tracking-wider mb-0.5">旧版固件 (Base)</div>
                        <div v-if="!f1" class="text-[14px] text-text-secondary">点击或拖入 .bin 文件</div>
                        <div v-else class="text-[14px] font-mono font-medium text-text">{{ f1.name }}</div>
                    </div>
                    <X v-if="f1" size="18" class="text-text-muted hover:text-danger cursor-pointer" @click.stop="f1 = null" />
                </div>
            </div>

            <div class="flex justify-center">
                <div class="w-8 h-8 rounded-full bg-border/50 flex items-center justify-center">
                    <ArrowDown size="16" class="text-text-muted" />
                </div>
            </div>

            <div 
                class="dropzone group" 
                :class="f2 && 'dropzone-active border-success/50 bg-success/5'" 
                @click="$refs.input2.click()" 
                @dragover.prevent 
                @drop.prevent="f2 = $event.dataTransfer.files[0]"
            >
                <input type="file" ref="input2" accept=".bin" @change="f2 = $event.target.files[0]" class="hidden" />
                <div class="flex items-center gap-4 w-full px-4">
                    <div class="w-12 h-12 rounded-xl bg-background border border-border flex items-center justify-center group-hover:border-border-hover transition-colors">
                        <Zap :class="f2 ? 'text-success' : 'text-text-muted'" size="24" />
                    </div>
                    <div class="flex-1 text-left">
                        <div class="text-[11px] font-bold text-text-muted uppercase tracking-wider mb-0.5">新版固件 (Target)</div>
                        <div v-if="!f2" class="text-[14px] text-text-secondary">点击或拖入 .bin 文件</div>
                        <div v-else class="text-[14px] font-mono font-medium text-text">{{ f2.name }}</div>
                    </div>
                    <X v-if="f2" size="18" class="text-text-muted hover:text-danger cursor-pointer" @click.stop="f2 = null" />
                </div>
            </div>
        </div>

        <div class="flex flex-col gap-4">
            <button 
                type="button" 
                class="ctrl-btn-primary h-12 text-[15px] font-bold shadow-lg shadow-white/5" 
                :disabled="!f1 || !f2 || generating" 
                @click="onGenerate"
            >
                <RefreshCw v-if="generating" size="18" class="animate-spin" />
                <Sparkles v-else size="18" />
                <span>{{ generating ? '正在生成差分包...' : '立即生成' }}</span>
            </button>

            <div v-if="result" class="animate-in fade-in slide-in-from-top-4 duration-500">
                <div class="p-4 rounded-xl bg-success/10 border border-success/20 flex items-center gap-4">
                    <div class="w-10 h-10 rounded-lg bg-success/20 flex items-center justify-center text-success">
                        <Check size="20" />
                    </div>
                    <div class="flex-1 min-w-0">
                        <div class="text-[12px] font-bold text-success uppercase tracking-wider mb-0.5">生成成功</div>
                        <div class="text-[14px] font-mono font-medium text-text truncate">{{ result.filename }}</div>
                    </div>
                    <div class="text-right">
                        <div class="text-[12px] font-mono font-medium text-text-muted">{{ formatSize(result.size) }}</div>
                    </div>
                </div>
            </div>
        </div>
    </section>
</template>

<script setup>
import { ref } from 'vue';
import { History, Zap, ArrowDown, X, RefreshCw, Sparkles, Check } from 'lucide-vue-next';
import { useApi } from '../composables/useApi';
import { toast } from '../lib/toast';

const { api } = useApi();
const f1 = ref(null);
const f2 = ref(null);
const generating = ref(false);
const result = ref(null);

const onGenerate = async () => {
    if (!f1.value || !f2.value) return;
    generating.value = true;
    result.value = null;
    try {
        const form = new FormData();
        form.append('f1', f1.value);
        form.append('f2', f2.value);
        const data = await api('/api/admin/dfota/generate', { method: 'POST', body: form });
        result.value = data;
        toast.success('差分包生成成功');
        emit('success');
    } catch (e) {
        toast.error('生成失败', e.message);
    } finally {
        generating.value = false;
    }
};

const emit = defineEmits(['success']);

const formatSize = (b) => {
    if (!b) return '0 B';
    if (b < 1024) return b + ' B';
    if (b < 1048576) return (b / 1024).toFixed(1) + ' KB';
    return (b / 1048576).toFixed(1) + ' MB';
};
</script>

<style scoped>
.dropzone {
    display: flex; 
    align-items: center;
    min-height: 80px; 
    padding: 12px; 
    border: 1px dashed var(--color-border);
    border-radius: 16px; 
    background: var(--color-surface); 
    cursor: pointer; 
    transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.dropzone:hover { 
    border-color: var(--color-border-hover); 
    background: var(--color-surface-hover);
}
.dropzone-active { 
    border-style: solid;
}
</style>
