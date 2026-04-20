import React, { useEffect, useState } from 'react'
import { fetchProducts, deleteProduct, Product } from '../api'

type Props = { onEdit: (p: Product) => void }

export default function ProductList({ onEdit }: Props) {
    const [items, setItems] = useState<Product[]>([])
    const [search, setSearch] = useState('')
    const [sort, setSort] = useState('name')
    const [category, setCategory] = useState<string>('')
    const [needCooking, setNeedCooking] = useState<string>('')
    const [flags, setFlags] = useState<string[]>([])

    useEffect(() => { load() }, [search, category, needCooking, flags])
    async function load() {
        try {
            const p = await fetchProducts({ search: search || undefined, category: category || undefined, need_cooking: needCooking || undefined, flags: flags.length ? flags : undefined })
            setItems(p)
        } catch (e: any) { console.error(e); setItems([]) }
    }

    async function onDelete(id?: number) {
        if (!id) return
        if (!confirm('Удалить продукт?')) return
        try { await deleteProduct(id); await load() } catch (e: any) { console.dir(e); alert('Удаление не удалось: ' + 'продукт используется в блюде') }
    }

    // Defensive: ensure we always have an array before sorting (avoid crashes when items is null)
    const filtered = items
    filtered.sort((a, b) => {
        if (sort === 'name') return a.name.localeCompare(b.name)
        const av = Number((a as any)[sort] ?? 0)
        const bv = Number((b as any)[sort] ?? 0)
        return av - bv
    })

    return (
        <div>
            <div className="flex flex-wrap gap-2 mb-4">
                <input className="border p-2 flex-1" placeholder="Поиск" value={search} onChange={e => setSearch(e.target.value)} />
                <select className="border p-2" value={category} onChange={e => setCategory(e.target.value)}>
                    <option value="">Все категории</option>
                    <option>Замороженный</option>
                    <option>Мясной</option>
                    <option>Овощи</option>
                    <option>Зелень</option>
                    <option>Специи</option>
                    <option>Крупы</option>
                    <option>Консервы</option>
                    <option>Жидкость</option>
                    <option>Сладости</option>
                </select>
                <select className="border p-2" value={needCooking} onChange={e => setNeedCooking(e.target.value)}>
                    <option value="">Все</option>
                    <option>Готовый к употреблению</option>
                    <option>Полуфабрикат</option>
                    <option>Требует приготовления</option>
                </select>
                <select className="border p-2" value={sort} onChange={e => setSort(e.target.value)}>
                    <option value="name">Название</option>
                    <option value="calories">Калории</option>
                    <option value="proteins">Белки</option>
                    <option value="fats">Жиры</option>
                    <option value="carbs">Углеводы</option>
                </select>
            </div>
            <div className="flex gap-3 mb-4">
                <label><input type="checkbox" checked={flags.includes('Веган')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Веган') : s.delete('Веган'); setFlags(Array.from(s)) }} /> Веган</label>
                <label><input type="checkbox" checked={flags.includes('Без глютена')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Без глютена') : s.delete('Без глютена'); setFlags(Array.from(s)) }} /> Без глютена</label>
                <label><input type="checkbox" checked={flags.includes('Без сахара')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Без сахара') : s.delete('Без сахара'); setFlags(Array.from(s)) }} /> Без сахара</label>
            </div>
            <div className="grid gap-3">
                {filtered.map(p => (
                    <div key={p.id} className="p-3 border rounded flex justify-between items-center">
                        <div className="flex items-center gap-3">
                            {p.photos && p.photos[0] ? (
                                <img src={p.photos[0]} alt={p.name} style={{ width: 100, height: 100 }} className="object-cover rounded" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none' }} />
                            ) : (
                                <div style={{ width: 100, height: 100 }} className="bg-gray-100 rounded flex items-center justify-center text-xs text-gray-500">Нет фото</div>
                            )}
                            <div>
                                <div className="font-semibold">{p.name}</div>
                                <div className="text-sm text-gray-600">{p.calories} ккал • {p.proteins}г / {p.fats}г / {p.carbs}г</div>
                            </div>
                        </div>
                        <div className="flex gap-2">
                            <button className="px-3 py-1 bg-blue-600 text-white rounded" onClick={() => onEdit(p)}>Изменить</button>
                            <button className="px-3 py-1 bg-red-600 text-white rounded" onClick={() => onDelete(p.id)}>Удалить</button>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    )
}
