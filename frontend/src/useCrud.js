import { onMounted, onUnmounted, ref } from 'vue'
import { api } from './api'

// State bersama halaman daftar: muat data, form tambah/edit, dan konfirmasi hapus.
export function useCrud(path) {
  const items = ref([])
  const loading = ref(true)
  const error = ref('')
  const form = ref(null)
  const deleting = ref(null)
  const formError = ref('')
  const saving = ref(false)
  const notice = ref('')
  let timer

  async function load() {
    try {
      items.value = await api(path)
      error.value = ''
    } catch (e) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }
  function open(value) { formError.value = ''; form.value = value }
  function askDelete(item) { formError.value = ''; deleting.value = item }

  function notify(text) {
    clearTimeout(timer)
    notice.value = text
    timer = setTimeout(() => { notice.value = '' }, 3500)
  }

  async function run(request, close, message) {
    if (saving.value) return
    saving.value = true
    formError.value = ''
    try {
      await request()
      close()
      notify(message)
      await load()
    } catch (e) {
      formError.value = e.message
    } finally {
      saving.value = false
    }
  }
  const save = () => run(() => {
    const { id, ...body } = form.value
    return api(id ? `${path}/${id}` : path, { method: id ? 'PUT' : 'POST', body })
  }, () => { form.value = null }, 'Perubahan tersimpan')
  const remove = () => run(
    () => api(`${path}/${deleting.value.id}`, { method: 'DELETE' }),
    () => { deleting.value = null },
    'Data berhasil dihapus',
  )

  onMounted(load)
  onUnmounted(() => clearTimeout(timer))
  return { items, loading, error, form, deleting, formError, saving, notice, open, askDelete, save, remove, run }
}
