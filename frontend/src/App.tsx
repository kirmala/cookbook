import React, {useEffect, useState} from 'react'
import ProductList from './components/ProductList'
import ProductForm from './components/ProductForm'
import DishList from './components/DishList'
import DishForm from './components/DishForm'
import { Product, Dish } from './api'

type View = 'products' | 'dishes'

export default function App(){
  const [view, setView] = useState<View>('products')
  const [editingProduct, setEditingProduct] = useState<Product | null>(null)
  const [editingDish, setEditingDish] = useState<Dish | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  function onSaved(){ setEditingProduct(null); setEditingDish(null); setReloadKey(k=>k+1) }

  return (
    <div className="p-6 max-w-4xl mx-auto">
      <header className="flex items-center justify-between mb-6">
        <h1 className="text-3xl font-bold">Книга рецептов</h1>
        <nav className="space-x-2">
          <button className={`px-3 py-1 rounded ${view==='products'?'bg-blue-600 text-white':'border'}`} onClick={()=>setView('products')}>Продукты</button>
          <button className={`px-3 py-1 rounded ${view==='dishes'?'bg-blue-600 text-white':'border'}`} onClick={()=>setView('dishes')}>Блюда</button>
        </nav>
      </header>

      {view==='products' ? (
        <div className="grid grid-cols-2 gap-6">
          <div>
            <div className="mb-4 flex justify-between items-center">
              <h2 className="text-xl font-semibold">Продукты</h2>
              <button className="px-3 py-1 bg-green-600 text-white rounded" onClick={()=>setEditingProduct({name:'',photos:[],calories:0,proteins:0,fats:0,carbs:0,category:'',need_cooking:'',flags:[]})}>Создать</button>
            </div>
            <ProductList key={reloadKey} onEdit={(p)=>setEditingProduct(p)} />
          </div>
          <div>
            <h2 className="text-xl font-semibold mb-2">Редактор</h2>
            <div className="p-4 border rounded bg-white">
              <ProductForm product={editingProduct} onSaved={onSaved} />
            </div>
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-6">
          <div>
            <div className="mb-4 flex justify-between items-center">
              <h2 className="text-xl font-semibold">Блюда</h2>
              <button className="px-3 py-1 bg-green-600 text-white rounded" onClick={()=>setEditingDish({name:'',photos:[],calories:0,proteins:0,fats:0,carbs:0,composition:[{product_id:0,quantity:100}],portion_size:100,category:'',flags:[]})}>Создать</button>
            </div>
            <DishList key={reloadKey} onEdit={(d)=>setEditingDish(d)} />
          </div>
          <div>
            <h2 className="text-xl font-semibold mb-2">Редактор</h2>
            <div className="p-4 border rounded bg-white">
              <DishForm dish={editingDish} onSaved={onSaved} />
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
