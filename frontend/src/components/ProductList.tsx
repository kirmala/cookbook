import React, { useEffect, useState } from 'react'
import { fetchProducts, deleteProduct, Product } from '../api'

type Props = { onEdit: (p: Product) => void }

function formatDate(dateStr: string): string {
    const date = new Date(dateStr)
    return date.toLocaleString('ru-RU')
}

export default function ProductList({ onEdit }: Props) {
    const [items, setItems] = useState<Product[]>([])
    const [search, setSearch] = useState('')
    const [selectedProduct, setSelectedProduct] = useState<Product | null>(null)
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
                    <div key={p.id} className="p-3 border rounded flex justify-between items-center cursor-pointer hover:bg-gray-50 transition" onClick={() => setSelectedProduct(p)}>
                        <div className="flex items-center gap-3 flex-1">
                            {p.photos && p.photos[0] ? (
                                <img src={p.photos[0]} alt={p.name} style={{ width: 100, height: 100 }} className="object-cover rounded" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none' }} />
                            ) : (
                                <div style={{ width: 100, height: 100 }} className="bg-gray-100 rounded flex items-center justify-center text-xs text-gray-500">Нет фото</div>
                            )}
                            <div>
                                <div className="font-semibold">{p.name}</div>
                                <div className="text-sm text-gray-600">{Math.round(p.calories * 100) / 100} ккал • {Math.round(p.proteins * 100) / 100}г / {Math.round(p.fats * 100) / 100}г / {Math.round(p.carbs * 100) / 100}г</div>
                                <div className="text-xs text-gray-500">Создано: {formatDate(p.created_at)}</div>
                                {p.updated_at && <div className="text-xs text-gray-500">Обновлено: {formatDate(p.updated_at)}</div>}
                            </div>
                        </div>
                        <div className="flex gap-2" onClick={(e) => e.stopPropagation()}>
                            <button className="px-3 py-1 bg-blue-600 text-white rounded" onClick={() => onEdit(p)}>Изменить</button>
                            <button className="px-3 py-1 bg-red-600 text-white rounded" onClick={() => onDelete(p.id)}>Удалить</button>
                        </div>
                    </div>
                ))}
            </div>

            {selectedProduct && (
                <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50" onClick={() => setSelectedProduct(null)}>
                    <div className="bg-white rounded-lg max-w-2xl w-full max-h-screen overflow-y-auto" onClick={(e) => e.stopPropagation()}>
                        <div className="p-6">
                            <div className="flex justify-between items-center mb-4">
                                <h2 className="text-2xl font-semibold">{selectedProduct.name}</h2>
                                <button onClick={() => setSelectedProduct(null)} className="text-gray-500 hover:text-gray-700 text-2xl">✕</button>
                            </div>
                            
                            {selectedProduct.photos && selectedProduct.photos.length > 0 && (
                                <div className="mb-4">
                                    <h3 className="font-semibold mb-2">Фотографии:</h3>
                                    <div className="grid grid-cols-2 gap-2">
                                        {selectedProduct.photos.map((photo, idx) => (
                                            <img key={idx} src={photo} alt={`${selectedProduct.name} ${idx + 1}`} className="w-full h-48 object-cover rounded" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none' }} />
                                        ))}
                                    </div>
                                </div>
                            )}

                            <div className="grid grid-cols-2 gap-4 mb-4">
                                <div>
                                    <div className="text-gray-600">Калории (на 100 г)</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedProduct.calories * 100) / 100}</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Категория</div>
                                    <div className="text-lg font-semibold">{selectedProduct.category}</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Белки</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedProduct.proteins * 100) / 100}г</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Жиры</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedProduct.fats * 100) / 100}г</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Углеводы</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedProduct.carbs * 100) / 100}г</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Статус приготовления</div>
                                    <div className="text-lg font-semibold">{selectedProduct.need_cooking}</div>
                                </div>
                            </div>

                            {selectedProduct.composition && (
                                <div className="mb-4">
                                    <div className="text-gray-600 font-semibold">Состав</div>
                                    <div className="text-gray-700">{selectedProduct.composition}</div>
                                </div>
                            )}

                            {selectedProduct.flags && selectedProduct.flags.length > 0 && (
                                <div className="mb-4">
                                    <div className="text-gray-600 font-semibold mb-2">Тэги</div>
                                    <div className="flex gap-2">
                                        {selectedProduct.flags.map((flag, idx) => (
                                            <span key={idx} className="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-sm">{flag}</span>
                                        ))}
                                    </div>
                                </div>
                            )}

                            <div className="mb-4 text-sm text-gray-500 space-y-1">
                                <div>Создано: {formatDate(selectedProduct.created_at)}</div>
                                {selectedProduct.updated_at && <div>Обновлено: {formatDate(selectedProduct.updated_at)}</div>}
                            </div>

                            <div className="flex gap-2">
                                <button className="flex-1 px-4 py-2 bg-blue-600 text-white rounded" onClick={() => { onEdit(selectedProduct); setSelectedProduct(null) }}>Редактировать</button>
                                <button className="flex-1 px-4 py-2 bg-gray-300 text-gray-800 rounded" onClick={() => setSelectedProduct(null)}>Закрыть</button>
                            </div>
                        </div>
                    </div>
                </div>
            )}
        </div>
    )
}
