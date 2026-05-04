export type Product = {
  id?: number
  name: string
  photos?: string[]
  calories: number
  proteins: number
  fats: number
  carbs: number
  composition?: string | null
  category: string
  need_cooking: string
  flags?: string[]
  created_at: string
  updated_at?: string
}

export type DishItem = { product_id: number; quantity: number }

export type Dish = {
  id?: number
  name: string
  photos?: string[]
  calories: number
  proteins: number
  fats: number
  carbs: number
  composition: DishItem[]
  portion_size: number
  category: string
  flags?: string[]
  manual_kbju?: boolean
  created_at: string
  updated_at?: string
}

const json = (r: Response) => r.ok ? r.json() : r.text().then(t=>{ throw new Error(t) })

const BASE = ((import.meta as any).env && (import.meta as any).env.VITE_API_BASE) || 'http://localhost:8080'
const api = (path: string) => (BASE ? `${BASE}${path}` : path)

export async function fetchProducts(opts?: { category?: string; need_cooking?: string; flags?: string[]; search?: string; sort?: string }): Promise<Product[]> {
  const qs = new URLSearchParams()
  if(opts?.category) qs.append('category', opts.category)
  if(opts?.need_cooking) qs.append('need_cooking', opts.need_cooking)
  if(opts?.search) qs.append('search', opts.search)
  if(opts?.sort) qs.append('sort', opts.sort)
  if(opts?.flags) { for(const f of opts.flags) qs.append('flags', f) }
  const url = api('/api/products' + (qs.toString()? ('?'+qs.toString()): ''))
  
  const data = await fetch(url).then(json)

  return Array.isArray(data) ? [...data] : []
}

export async function fetchProduct(id: number): Promise<Product> {
  return fetch(api(`/api/products/${id}`)).then(json)
}

export async function createProduct(p: Product): Promise<Product> {
  return fetch(api('/api/products'),{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(p)}).then(json)
}

export async function updateProduct(p: Product): Promise<void> {
  return fetch(api(`/api/products/${p.id}`),{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(p)}).then(r=>{ if(!r.ok) throw new Error(r.statusText) })
}

export async function deleteProduct(id: number): Promise<void> {
  return fetch(api(`/api/products/${id}`),{method:'DELETE'}).then(r=>{ if(!r.ok) throw new Error(r.statusText) })
}

export async function fetchDishes(opts?: { category?: string; flags?: string[]; search?: string }): Promise<Dish[]> { 
  const qs = new URLSearchParams()
  if(opts?.category) qs.append('category', opts.category)
  if(opts?.search) qs.append('search', opts.search)
  if(opts?.flags) { for(const f of opts.flags) qs.append('flags', f) }

  const url = api('/api/dishes' + (qs.toString()? ('?'+qs.toString()): ''))

  const data = await fetch(url).then(json)

  return Array.isArray(data) ? [...data] : []
}
export async function fetchDish(id: number): Promise<Dish> { return fetch(api(`/api/dishes/${id}`)).then(json) }
export async function createDish(d: Dish): Promise<Dish> { return fetch(api('/api/dishes'),{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(d)}).then(json) }
export async function updateDish(d: Dish): Promise<void> { return fetch(api(`/api/dishes/${d.id}`),{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(d)}).then(r=>{ if(!r.ok) throw new Error(r.statusText) }) }
export async function deleteDish(id: number): Promise<void> { return fetch(api(`/api/dishes/${id}`),{method:'DELETE'}).then(r=>{ if(!r.ok) throw new Error(r.statusText) }) }
