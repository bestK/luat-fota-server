import { ref } from 'vue';
import { useApi } from './useApi';
import { toast } from '../lib/toast';

export function useFiles() {
    const { api } = useApi();
    const files = ref([]);
    const loading = ref(false);

    const loadFiles = async () => {
        loading.value = true;
        try {
            const d = await api('/api/admin/files');
            files.value = (d.files || []).sort((a, b) => a.name.localeCompare(b.name));
        } catch (e) {
            if (e.message !== 'unauthorized') {
                toast.error('加载文件失败', e.message);
            }
        } finally {
            loading.value = false;
        }
    };

    const deleteFile = async (name) => {
        try {
            await api(`/api/admin/files/${encodeURIComponent(name)}`, { method: 'DELETE' });
            await loadFiles();
            toast.success('文件已删除');
        } catch (e) {
            toast.error('删除失败', e.message);
            throw e;
        }
    };

    const uploadFile = async (file) => {
        const form = new FormData();
        form.append('file', file);
        try {
            const data = await api('/api/admin/upload', { method: 'POST', body: form });
            await loadFiles();
            toast.success('上传成功');
            return data;
        } catch (e) {
            toast.error('上传失败', e.message);
            throw e;
        }
    };

    return {
        files,
        loading,
        loadFiles,
        deleteFile,
        uploadFile
    };
}
