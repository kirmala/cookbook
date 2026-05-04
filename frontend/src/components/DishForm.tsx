import React, { useEffect, useState } from 'react'
import { Dish, DishItem, fetchProducts, createDish, updateDish, Product } from '../api'

type Props = { dish?: Dish | null; onSaved: () => void }

const emptyDish: Dish = { name: '', photos: [], calories: 0, proteins: 0, fats: 0, carbs: 0, composition: [{ product_id: 0, quantity: 100 }], portion_size: 100, category: '', flags: [] }

export default function DishForm({ dish, onSaved }: Props) {
    const [d, setD] = useState<Dish>(dish || emptyDish)
    const [products, setProducts] = useState<Product[]>([])
    const [allowedFlags, setAllowedFlags] = useState<{ [k: string]: boolean }>({ "Веган": false, "Без глютена": false, "Без сахара": false })
    const [calTouched, setCalTouched] = useState(false)
    const [protTouched, setProtTouched] = useState(false)
    const [fatsTouched, setFatsTouched] = useState(false)
    const [carbsTouched, setCarbsTouched] = useState(false)
    const [portionTouched, setPortionTouched] = useState(false)
    const [categoryTouched, setCategoryTouched] = useState(false)
    useEffect(() => { 
        setD(dish || emptyDish); 
        fetchProducts().then(setProducts).catch(() => { }) 
        // If loading an existing dish, assume KBJU values are manually set if manual_kbju is true
        if (dish && dish.id) {
            setCalTouched(dish.manual_kbju || false)
            setProtTouched(dish.manual_kbju || false)
            setFatsTouched(dish.manual_kbju || false)
            setCarbsTouched(dish.manual_kbju || false)
            setPortionTouched(true)
        } else {
            setCalTouched(false)
            setProtTouched(false)
            setFatsTouched(false)
            setCarbsTouched(false)
            setPortionTouched(false)
        }
    }, [dish])

    function set<K extends keyof Dish>(k: K, v: Dish[K]) { 
        setD(prev => ({ ...prev, [k]: v })) 
        if (k === 'calories' || k === 'proteins' || k === 'fats' || k === 'carbs') {
            setD(prev => ({ ...prev, manual_kbju: true }))
        }
    }

    function setItem(i: number, it: DishItem) { const comp = [...d.composition]; comp[i] = it; set('composition', comp) }
    function addItem() { set('composition', [...d.composition, { product_id: products[0]?.id || 0, quantity: 100 }]) }
    function removeItem(i: number) { const comp = d.composition.filter((_, idx) => idx !== i); set('composition', comp) }

    function calculateKBJU() {
        let cal = 0, prot = 0, fats = 0, carbs = 0
        for (const it of d.composition) { const p = products.find(x => x.id === it.product_id); if (!p) continue; const f = it.quantity / 100; cal += p.calories * f; prot += p.proteins * f; fats += p.fats * f; carbs += p.carbs * f }
        return { cal: Math.round(cal * 100) / 100, prot: Math.round(prot * 100) / 100, fats: Math.round(fats * 100) / 100, carbs: Math.round(carbs * 100) / 100 }
    }

    function compositionTotalWeight(){
        let s = 0
        for (const it of d.composition) { s += Number(it.quantity || 0) }
        return s
    }

    useEffect(() => {
        const c = calculateKBJU()
        // always recalculate when composition changes
        set('calories', c.cal)
        set('proteins', c.prot)
        set('fats', c.fats)
        set('carbs', c.carbs)
        // reset touched flags and manual_kbju when composition changes
        setCalTouched(false)
        setProtTouched(false)
        setFatsTouched(false)
        setCarbsTouched(false)
        setD(prev => ({ ...prev, manual_kbju: false }))
        // auto-set portion size to sum of composition quantities unless user edited it
        const totalW = compositionTotalWeight()
        if (!portionTouched) set('portion_size', Math.round(totalW * 100) / 100)
        // update flags availability client-side
        const allowed = { "Веган": true, "Без глютена": true, "Без сахара": true }
        for (const it of d.composition) {
            const p = products.find(x => x.id === it.product_id); if (!p) { allowed["Веган"] = false; allowed["Без глютена"] = false; allowed["Без сахара"] = false; continue }
            const has = new Set(p.flags || [] as string[])
            if (!has.has('Веган')) allowed['Веган'] = false
            if (!has.has('Без глютена')) allowed['Без глютена'] = false
            if (!has.has('Без сахара')) allowed['Без сахара'] = false
        }
        setAllowedFlags(allowed)
        // drop flags that are no longer allowed
        const finalFlags = (d.flags || []).filter(f => (allowed as any)[f])
        if (finalFlags.length !== (d.flags || []).length) set('flags', finalFlags)
    }, [d.composition, products])

    // keep categoryTouched in sync when dish prop changes
    useEffect(() => {
        setCategoryTouched(Boolean(dish && dish.category))
    }, [dish])

    // when products load or composition changes, ensure composition product ids exist
    useEffect(() => {
        if ((d.photos || []).length > 5) set('photos', (d.photos || []).slice(0, 5))
    }, [d.photos])

    async function submit(e: React.FormEvent) {
        e.preventDefault()
    if (d.name.length < 2) return alert('Название слишком короткое')
    if (d.composition.length === 0) return alert('Требуется состав')
    const totalW = compositionTotalWeight()
    const usedPortionForCheck = portionTouched ? d.portion_size : (totalW || d.portion_size || 0)
    if ((usedPortionForCheck || 0) <= 0) return alert('Размер порции должен быть > 0')
    if (!d.category) return alert('Требуется категория')
        // ensure products exist
        for (const it of d.composition) { if (!products.find(p => p.id === it.product_id)) return alert('Состав содержит неизвестный продукт') }
        // validate photos
        if ((d.photos || []).length > 5) return alert('Максимум 5 фотографий')
        for (const u of (d.photos || [])) { if (!u) continue; try { new URL(u) } catch (e) { return alert('Неверная ссылка на фото: ' + u) } }
        // per-100g KBJU check: use provided values if user touched them; otherwise use calculated
    const c = calculateKBJU()
    const usedProt = protTouched ? d.proteins : c.prot
    const usedFats = fatsTouched ? d.fats : c.fats
    const usedCarbs = carbsTouched ? d.carbs : c.carbs
    const totalW2 = compositionTotalWeight()
    const usedPortion = portionTouched ? d.portion_size : (totalW2 || d.portion_size || 0)
    const per100prot = (usedProt / usedPortion) * 100.0
    const per100fats = (usedFats / usedPortion) * 100.0
    const per100carbs = (usedCarbs / usedPortion) * 100.0
        if (per100prot + per100fats + per100carbs > 100.0001) return alert('Сумма БЖУ на 100 г больше 100')
        try { if (d.id) await updateDish(d); else await createDish(d); onSaved() } catch (e: any) { alert('Сохранение не удалось: ' + e.message) }
    }

    return (
        <form onSubmit={submit} className="space-y-3">
            <div>
                <label className="block font-medium">Название</label>
                <input className="border p-2 w-full" value={d.name} onChange={e => {
                    const raw = e.target.value
                    // detect macros like !десерт, !первое, !второе, !напиток, !салат, !суп, !перекус
                    const re = /!(десерт|первое|второе|напиток|салат|суп|перекус)/i
                    const m = re.exec(raw)
                    if (m) {
                        // mapping to category labels used in the select
                        const map: { [k: string]: string } = {
                            'десерт': 'Десерт', 'первое': 'Первое', 'второе': 'Второе', 'напиток': 'Напиток', 'салат': 'Салат', 'суп': 'Суп', 'перекус': 'Перекус'
                        }
                        const macro = m[1].toLowerCase()
                        const cat = map[macro]
                        // remove only the first occurrence of the macro and trim extra spaces
                        const cleaned = raw.replace(m[0], '').replace(/\s+/g, ' ').trim()
                        set('name', cleaned)
                        // apply category only if user hasn't chosen one in the form
                        if (!categoryTouched && (!d.category || d.category === '')) set('category', cat)
                    } else {
                        set('name', raw)
                    }
                }} />
                <div>
                    <label className="block">БЖУ (ккал/белки/жиры/углеводы) — автоматически (редактируемые)</label>
                    <div className="grid grid-cols-4 gap-2">
                        <input type="number" step="0.01" className="border p-2" value={Math.round(d.calories * 100) / 100} onChange={e => { set('calories', Math.round(Number(e.target.value) * 100) / 100); setCalTouched(true) }} />
                        <input type="number" step="0.01" className="border p-2" value={Math.round(d.proteins * 100) / 100} onChange={e => { set('proteins', Math.round(Number(e.target.value) * 100) / 100); setProtTouched(true) }} />
                        <input type="number" step="0.01" className="border p-2" value={Math.round(d.fats * 100) / 100} onChange={e => { set('fats', Math.round(Number(e.target.value) * 100) / 100); setFatsTouched(true) }} />
                        <input type="number" step="0.01" className="border p-2" value={Math.round(d.carbs * 100) / 100} onChange={e => { set('carbs', Math.round(Number(e.target.value) * 100) / 100); setCarbsTouched(true) }} />
                    </div>
                    <div className="text-xs text-gray-500">Если вы измените эти поля, они переопределят автоматический расчет.</div>
                </div>
            </div>
            <div>
                <label className="block">Фотографии (до 5 ссылок)</label>
                <div className="space-y-2">
                    {(d.photos||[]).map((photo, idx)=> (
                        <div key={idx} className="flex gap-2">
                            <input className="border p-2 w-full" placeholder="ссылка на фото" value={photo||''} onChange={e=>{
                                const arr = [...(d.photos||[])]
                                arr[idx] = e.target.value
                                set('photos', arr)
                            }} />
                            <button type="button" onClick={()=>{
                                const arr = (d.photos||[]).filter((_,i)=> i !== idx)
                                set('photos', arr)
                            }} className="px-3 py-2 bg-red-600 text-white rounded whitespace-nowrap">Удалить</button>
                        </div>
                    ))}
                </div>
                <button type="button" onClick={()=>{
                    if((d.photos||[]).length >= 5) return alert('Максимум 5 фотографий')
                    const arr = [...(d.photos||[]), '']
                    set('photos', arr)
                }} className="mt-2 px-4 py-2 bg-blue-600 text-white rounded">+ Добавить ссылку на фото</button>
            </div>

            <div>
                <label className="block">Флаги</label>
                <div className="flex gap-3">
                    <label className="flex items-center gap-2"><input type="checkbox" checked={d.flags?.includes('Веган') || false} disabled={!allowedFlags['Веган']} onChange={e => {
                        const s = new Set(d.flags || []); e.target.checked ? s.add('Веган') : s.delete('Веган'); set('flags', Array.from(s))
                    }} /> Веган</label>
                    <label className="flex items-center gap-2"><input type="checkbox" checked={d.flags?.includes('Без глютена') || false} disabled={!allowedFlags['Без глютена']} onChange={e => {
                        const s = new Set(d.flags || []); e.target.checked ? s.add('Без глютена') : s.delete('Без глютена'); set('flags', Array.from(s))
                    }} /> Без глютена</label>
                    <label className="flex items-center gap-2"><input type="checkbox" checked={d.flags?.includes('Без сахара') || false} disabled={!allowedFlags['Без сахара']} onChange={e => {
                        const s = new Set(d.flags || []); e.target.checked ? s.add('Без сахара') : s.delete('Без сахара'); set('flags', Array.from(s))
                    }} /> Без сахара</label>
                </div>
            </div>
            <div>
                <label className="block">Состав</label>
                <div className="space-y-2">
                    {d.composition.map((it, idx) => (
                        <div key={idx} className="flex gap-2 items-center">
                            <select className="border p-2 flex-1" value={it.product_id} onChange={e => setItem(idx, { ...it, product_id: Number(e.target.value) })}>
                                <option value={0}>Выберите продукт</option>
                                {products.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
                            </select>
                            <input className="border p-2 w-32" type="number" value={Math.round(it.quantity * 100) / 100} onChange={e => setItem(idx, { ...it, quantity: Math.round(Number(e.target.value) * 100) / 100 })} />
                            <button type="button" className="px-2 py-1 bg-red-600 text-white rounded" onClick={() => removeItem(idx)}>×</button>
                        </div>
                    ))}
                    <div>
                        <button type="button" className="px-3 py-1 bg-gray-600 text-white rounded" onClick={addItem}>Добавить ингредиент</button>
                    </div>
                </div>
            </div>



                    <div>
                        <label className="block">Размер порции (г)</label>
                        <input type="number" className="border p-2" value={Math.round(d.portion_size * 100) / 100} onChange={e => { set('portion_size', Math.round(Number(e.target.value) * 100) / 100); setPortionTouched(true) }} />
                    </div>
                    <div>
                        <label className="block">Категория</label>
                <select className="border p-2 w-full" value={d.category} onChange={e => { set('category', e.target.value); setCategoryTouched(e.target.value !== '') }}>
                    <option value="">Выбрать</option>
                    <option>Десерт</option>
                    <option>Первое</option>
                    <option>Второе</option>
                    <option>Напиток</option>
                    <option>Салат</option>
                    <option>Суп</option>
                    <option>Перекус</option>
                </select>
            </div>

            <div className="flex gap-2">
                <button className="px-4 py-2 bg-green-600 text-white rounded" type="submit">Сохранить</button>
            </div>
        </form>
    )
}
