import { ref, computed } from 'vue';
import { useApi } from './useApi';
import { toast } from '../lib/toast';

export function useFirmware() {
    const { api } = useApi();
    const firmwares = ref([]);
    const firmwareSearch = ref('');
    const loading = ref(false);

    const loadFirmwares = async () => {
        loading.value = true;
        try {
            const d = await api('/api/admin/firmwares');
            firmwares.value = d.firmwares || [];
        } catch (e) {
            if (e.message !== 'unauthorized') {
                toast.error('加载版本失败', e.message);
            }
        } finally {
            loading.value = false;
        }
    };

    const filteredFirmwares = computed(() => {
        const kw = firmwareSearch.value.trim().toLowerCase();
        if (!kw) return firmwares.value;
        return firmwares.value.filter(i => 
            [i.project_key, i.core_name, i.app_version, i.filename, String(i.core_version || '')]
                .some(v => String(v).toLowerCase().includes(kw))
        );
    });

    const deleteFirmware = async (fw) => {
        try {
            await api('/api/admin/firmwares', {
                method: 'DELETE',
                body: JSON.stringify(fw),
                headers: { 'Content-Type': 'application/json' }
            });
            await loadFirmwares();
            toast.success('版本已删除');
        } catch (e) {
            toast.error('删除失败', e.message);
            throw e;
        }
    };

    const saveFirmware = async (payload, isEdit) => {
        try {
            if (!isEdit) {
                await api('/api/admin/firmwares', {
                    method: 'POST',
                    body: JSON.stringify(payload),
                    headers: { 'Content-Type': 'application/json' }
                });
            } else {
                await api('/api/admin/firmwares', {
                    method: 'PUT',
                    body: JSON.stringify(payload),
                    headers: { 'Content-Type': 'application/json' }
                });
            }
            await loadFirmwares();
            toast.success('保存成功');
        } catch (e) {
            toast.error('保存失败', e.message);
            throw e;
        }
    };

    return {
        firmwares,
        firmwareSearch,
        filteredFirmwares,
        loading,
        loadFirmwares,
        deleteFirmware,
        saveFirmware
    };
}
