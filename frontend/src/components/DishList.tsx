import React, { useEffect, useState } from 'react'
import { fetchDishes, deleteDish, Dish } from '../api'

type Props = { onEdit: (d: Dish) => void }

export default function DishList({ onEdit }: Props) {
    const [items, setItems] = useState<Dish[]>([])
    const [category, setCategory] = useState('')
    const [flags, setFlags] = useState<string[]>([])
    const [search, setSearch] = useState('')
    useEffect(() => { load() }, [category, flags, search])
    async function load() {
        try {
            const d = await fetchDishes({
                category: category || undefined,
                flags: flags.length ? flags : undefined,
                search: search || undefined
            })

            setItems(d) // уже гарантированно массив
        } catch (e: any) {
            console.error(e)
            setItems([])
        }
    }

    async function onDelete(id?: number) { if (!id) return; if (!confirm('Удалить блюдо?')) return; try { await deleteDish(id); await load() } catch (e: any) { alert('Удаление не удалось: ' + e.message) } }

    return (
        <div>
            <div className="flex gap-2 mb-4">
                <input className="border p-2 flex-1" placeholder="Поиск" value={search} onChange={e => setSearch(e.target.value)} />
                <select className="border p-2" value={category} onChange={e => setCategory(e.target.value)}>
                    <option value="">Все категории</option>
                    <option>Десерт</option>
                    <option>Первое</option>
                    <option>Второе</option>
                    <option>Напиток</option>
                    <option>Салат</option>
                    <option>Суп</option>
                    <option>Перекус</option>
                </select>
            </div>
            <div className="flex gap-3 mb-4">
                <label><input type="checkbox" checked={flags.includes('Веган')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Веган') : s.delete('Веган'); setFlags(Array.from(s)) }} /> Веган</label>
                <label><input type="checkbox" checked={flags.includes('Без глютена')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Без глютена') : s.delete('Без глютена'); setFlags(Array.from(s)) }} /> Без глютена</label>
                <label><input type="checkbox" checked={flags.includes('Без сахара')} onChange={e => { const s = new Set(flags); e.target.checked ? s.add('Без сахара') : s.delete('Без сахара'); setFlags(Array.from(s)) }} /> Без сахара</label>
            </div>
            <div className="grid gap-3">
                {items.map(p => (
                    <div key={p.id} className="p-3 border rounded flex justify-between items-center">
                        <div className="flex items-center gap-3">
                            {p.photos && p.photos[0] ? (
                                <img src={p.photos[0]} alt={p.name} style={{width:100, height:100}} className="object-cover rounded" onError={(e)=>{ (e.target as HTMLImageElement).style.display='none' }} />
                            ) : (
                                <div style={{width:100, height:100}} className="bg-gray-100 rounded flex items-center justify-center text-xs text-gray-500">Нет фото</div>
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
