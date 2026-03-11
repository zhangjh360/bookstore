import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { addToCart, fetchCart, removeCartItem, updateCartItem } from '@/api/cart'
import type { CartItem } from '@/types'

export const useCartStore = defineStore('user-cart', () => {
  const items = ref<CartItem[]>([])
  const loading = ref(false)

  const totalCount = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0))
  const totalPrice = computed(() => items.value.reduce((sum, item) => sum + item.price * item.quantity, 0))

  async function loadCart() {
    loading.value = true
    try {
      items.value = await fetchCart()
    } finally {
      loading.value = false
    }
  }

  async function add(bookId: number, quantity = 1) {
    await addToCart({ book_id: bookId, quantity })
    await loadCart()
  }

  async function changeQuantity(id: number, quantity: number) {
    await updateCartItem(id, { quantity })
    await loadCart()
  }

  async function remove(id: number) {
    await removeCartItem(id)
    await loadCart()
  }

  function clearLocal() {
    items.value = []
  }

  return {
    items,
    loading,
    totalCount,
    totalPrice,
    loadCart,
    add,
    changeQuantity,
    remove,
    clearLocal
  }
})
