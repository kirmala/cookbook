import React, { useEffect, useState } from 'react'
import { createProduct, updateProduct, Product, fetchProducts } from '../api'

type Props = { product?: Product | null; onSaved: ()=>void }

const empty: Product = { name: '', photos: [], calories: 0, proteins: 0, fats: 0, carbs: 0, composition: null, category: '', need_cooking: '', flags: [] }

export default function ProductForm({product, onSaved}: Props){
  const [p, setP] = useState<Product>(product || empty)
  useEffect(()=> setP(product || empty), [product])

  function set<K extends keyof Product>(k: K, v: Product[K]){ setP(prev=> ({...prev, [k]: v})) }

  function kbjuSum(){ return (p.proteins||0) + (p.fats||0) + (p.carbs||0) }

  async function submit(e: React.FormEvent){
    e.preventDefault()
      if(p.name.length < 2) return alert('Название слишком короткое')
      if(!p.category) return alert('Требуется категория')
      if(!p.need_cooking) return alert('Требуется поле статуса приготовления')
      if(kbjuSum() > 100.0001) return alert('Сумма белков+жиров+углеводов > 100')
      if((p.photos||[]).length > 5) return alert('Максимум 5 фотографий')
    // validate photo urls
    for(const u of (p.photos||[])){
      if(!u) continue
      try{ new URL(u) }catch(e){ return alert('Invalid photo url: '+u) }
    }
    try{
      if(p.id) await updateProduct(p)
      else await createProduct(p)
      onSaved()
    }catch(e:any){ alert('Save failed: '+e.message) }
  }

  return (
    <form onSubmit={submit} className="space-y-3">
      <div>
        <label className="block font-medium">Название</label>
        <input className="border p-2 w-full" value={p.name} onChange={e=>set('name', e.target.value)} />
      </div>
      <div>
        <label className="block">Состав (текстовое описание, необязательно)</label>
        <textarea className="border p-2 w-full" rows={3} value={p.composition||''} onChange={e=>set('composition', e.target.value || null)} />
      </div>
      <div>
        <label className="block">Фотографии (до 5 ссылок)</label>
        <div className="space-y-2">
          {Array.from({length:5}).map((_,idx)=> (
            <input key={idx} className="border p-2 w-full" placeholder="ссылка на фото" value={p.photos?.[idx]||''} onChange={e=>{
              const arr = p.photos? [...p.photos] : [] as string[]
              arr[idx] = e.target.value
              set('photos', arr)
            }} />
          ))}
        </div>
      </div>
      <div className="grid grid-cols-3 gap-2">
        <div>
          <label className="block">Калории (на 100 г)</label>
          <input type="number" className="border p-2 w-full" value={p.calories} onChange={e=>set('calories', Number(e.target.value))} />
        </div>
        <div>
          <label className="block">Белки</label>
          <input type="number" className="border p-2 w-full" value={p.proteins} onChange={e=>set('proteins', Number(e.target.value))} />
        </div>
        <div>
          <label className="block">Жиры</label>
          <input type="number" className="border p-2 w-full" value={p.fats} onChange={e=>set('fats', Number(e.target.value))} />
        </div>
        <div className="col-span-3">
          <label className="block">Углеводы</label>
          <input type="number" className="border p-2 w-full" value={p.carbs} onChange={e=>set('carbs', Number(e.target.value))} />
        </div>
      </div>
      <div>Сумма БЖУ: {kbjuSum().toFixed(2)}</div>
      <div>
        <label className="block">Category</label>
        <select className="border p-2 w-full" value={p.category} onChange={e=>set('category', e.target.value)}>
          <option value="">Выбрать</option>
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
      </div>
      <div>
        <label className="block">Статус приготовления</label>
        <select className="border p-2 w-full" value={p.need_cooking} onChange={e=>set('need_cooking', e.target.value)}>
          <option value="">Выбрать</option>
          <option>Готовый к употреблению</option>
          <option>Полуфабрикат</option>
          <option>Требует приготовления</option>
        </select>
      </div>
      <div>
        <label className="block">Flags</label>
        <div className="flex gap-2">
          <label><input type="checkbox" checked={p.flags?.includes('Веган')||false} onChange={e=>{
            const flags = new Set(p.flags||[]); if(e.target.checked) flags.add('Веган'); else flags.delete('Веган'); set('flags', Array.from(flags))
          }} /> Веган</label>
          <label><input type="checkbox" checked={p.flags?.includes('Без глютена')||false} onChange={e=>{
            const flags = new Set(p.flags||[]); if(e.target.checked) flags.add('Без глютена'); else flags.delete('Без глютена'); set('flags', Array.from(flags))
          }} /> Без глютена</label>
          <label><input type="checkbox" checked={p.flags?.includes('Без сахара')||false} onChange={e=>{
            const flags = new Set(p.flags||[]); if(e.target.checked) flags.add('Без сахара'); else flags.delete('Без сахара'); set('flags', Array.from(flags))
          }} /> Без сахара</label>
        </div>
      </div>
      <div className="flex gap-2">
        <button className="px-4 py-2 bg-green-600 text-white rounded" type="submit">Сохранить</button>
      </div>
    </form>
  )
}
