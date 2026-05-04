import React, { useEffect, useState } from 'react'
import { fetchDishes, deleteDish, Dish, fetchProducts, Product } from '../api'

type Props = { onEdit: (d: Dish) => void }

function formatDate(dateStr: string): string {
    const date = new Date(dateStr)
    return date.toLocaleString('ru-RU')
}

export default function DishList({ onEdit }: Props) {
    const [items, setItems] = useState<Dish[]>([])
    const [category, setCategory] = useState('')
    const [flags, setFlags] = useState<string[]>([])
    const [search, setSearch] = useState('')
    const [selectedDish, setSelectedDish] = useState<Dish | null>(null)
    const [products, setProducts] = useState<Product[]>([])
    
    useEffect(() => { loadProducts() }, [])
    useEffect(() => { load() }, [category, flags, search])
    
    async function loadProducts() {
        try {
            const p = await fetchProducts()
            setProducts(p)
        } catch (e: any) {
            console.error(e)
        }
    }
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
                    <div key={p.id} className="p-3 border rounded flex justify-between items-center cursor-pointer hover:bg-gray-50 transition" onClick={() => setSelectedDish(p)}>
                        <div className="flex items-center gap-3 flex-1">
                            {p.photos && p.photos[0] ? (
                                <img src={p.photos[0]} alt={p.name} style={{width:100, height:100}} className="object-cover rounded" onError={(e)=>{ (e.target as HTMLImageElement).style.display='none' }} />
                            ) : (
                                <div style={{width:100, height:100}} className="bg-gray-100 rounded flex items-center justify-center text-xs text-gray-500">Нет фото</div>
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

            {selectedDish && (
                <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50" onClick={() => setSelectedDish(null)}>
                    <div className="bg-white rounded-lg max-w-2xl w-full max-h-screen overflow-y-auto" onClick={(e) => e.stopPropagation()}>
                        <div className="p-6">
                            <div className="flex justify-between items-center mb-4">
                                <h2 className="text-2xl font-semibold">{selectedDish.name}</h2>
                                <button onClick={() => setSelectedDish(null)} className="text-gray-500 hover:text-gray-700 text-2xl">✕</button>
                            </div>
                            
                            {selectedDish.photos && selectedDish.photos.length > 0 && (
                                <div className="mb-4">
                                    <h3 className="font-semibold mb-2">Фотографии:</h3>
                                    <div className="grid grid-cols-2 gap-2">
                                        {selectedDish.photos.map((photo, idx) => (
                                            <img key={idx} src={photo} alt={`${selectedDish.name} ${idx + 1}`} className="w-full h-48 object-cover rounded" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none' }} />
                                        ))}
                                    </div>
                                </div>
                            )}

                            <div className="grid grid-cols-2 gap-4 mb-4">
                                <div>
                                    <div className="text-gray-600">Калории (порция {selectedDish.portion_size}г)</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedDish.calories * 100) / 100}</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Категория</div>
                                    <div className="text-lg font-semibold">{selectedDish.category}</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Белки</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedDish.proteins * 100) / 100}г</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Жиры</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedDish.fats * 100) / 100}г</div>
                                </div>
                                <div>
                                    <div className="text-gray-600">Углеводы</div>
                                    <div className="text-lg font-semibold">{Math.round(selectedDish.carbs * 100) / 100}г</div>
                                </div>
                            </div>

                            {selectedDish.composition && selectedDish.composition.length > 0 && (
                                <div className="mb-4">
                                    <div className="text-gray-600 font-semibold mb-2">Состав</div>
                                    <div className="text-gray-700 text-sm space-y-1">
                                        {selectedDish.composition.map((comp, idx) => {
                                            const product = products.find(p => p.id === comp.product_id)
                                            return (
                                                <div key={idx}>
                                                    {product ? product.name : `Продукт ID ${comp.product_id}`}: {Math.round(comp.quantity * 100) / 100}г
                                                </div>
                                            )
                                        })}
                                    </div>
                                </div>
                            )}

                            {selectedDish.flags && selectedDish.flags.length > 0 && (
                                <div className="mb-4">
                                    <div className="text-gray-600 font-semibold mb-2">Тэги</div>
                                    <div className="flex gap-2">
                                        {selectedDish.flags.map((flag, idx) => (
                                            <span key={idx} className="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-sm">{flag}</span>
                                        ))}
                                    </div>
                                </div>
                            )}

                            <div className="mb-4 text-sm text-gray-500 space-y-1">
                                <div>Создано: {formatDate(selectedDish.created_at)}</div>
                                {selectedDish.updated_at && <div>Обновлено: {formatDate(selectedDish.updated_at)}</div>}
                            </div>

                            <div className="flex gap-2">
                                <button className="flex-1 px-4 py-2 bg-blue-600 text-white rounded" onClick={() => { onEdit(selectedDish); setSelectedDish(null) }}>Редактировать</button>
                                <button className="flex-1 px-4 py-2 bg-gray-300 text-gray-800 rounded" onClick={() => setSelectedDish(null)}>Закрыть</button>
                            </div>
                        </div>
                    </div>
                </div>
            )}
        </div>
    )
}
