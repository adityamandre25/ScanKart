export interface User {
  id: number;
  username: string;
  created_at: string;
}

export interface Product {
  id: number;
  sku: string;
  name: string;
  description: string;
  image_url: string;
  price: number;
  stock_quantity: number;
}

export interface CartItem {
  sku: string;
  name: string;
  image_url: string;
  unit_price: number;
  quantity: number;
  stock_quantity: number;
  item_total: number;
}

export interface CartResponse {
  items: CartItem[];
  final_amount: number;
}

const API_BASE = import.meta.env.VITE_API_URL ?? '';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers ?? {}),
    },
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data as T;
}

export const api = {
  signup: (username: string, password: string) =>
    request<User>('/auth/signup', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  login: (username: string, password: string) =>
    request<User>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  logout: () =>
    request<{ message: string }>('/auth/logout', {
      method: 'POST',
    }),

  getMe: () => request<User>('/api/me'),

  getProductBySKU: (sku: string) =>
    request<Product>(`/api/products/${encodeURIComponent(sku)}`),

  getCart: () => request<CartResponse>('/api/cart'),

  addToCart: (sku: string, quantity: number) =>
    request<CartResponse>('/api/cart/add', {
      method: 'POST',
      body: JSON.stringify({ sku, quantity }),
    }),

  updateCartItem: (sku: string, quantity: number) =>
    request<CartResponse>(`/api/cart/${encodeURIComponent(sku)}`, {
      method: 'PATCH',
      body: JSON.stringify({ quantity }),
    }),

  removeCartItem: (sku: string) =>
    request<CartResponse>(`/api/cart/${encodeURIComponent(sku)}`, {
      method: 'DELETE',
    }),

  getCartTotal: () => request<CartResponse>('/api/cart/total'),
};
