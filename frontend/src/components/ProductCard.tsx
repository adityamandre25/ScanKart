import { useState } from 'react';
import { Product } from '../services/api';

interface ProductCardProps {
  product: Product;
  onAddToCart: (sku: string, quantity: number) => Promise<void>;
  adding?: boolean;
}

export function ProductCard({ product, onAddToCart, adding }: ProductCardProps) {
  const [quantity, setQuantity] = useState(1);
  const inStock = product.stock_quantity > 0;

  const handleAdd = async () => {
    await onAddToCart(product.sku, quantity);
    setQuantity(1);
  };

  return (
    <div className="bg-white rounded-xl border border-slate-200 p-4 sm:p-5 flex flex-col sm:flex-row gap-4">
      {product.image_url && (
        <img
          src={product.image_url}
          alt={product.name}
          className="w-full sm:w-28 h-40 sm:h-28 object-cover rounded-lg border border-slate-100 shrink-0"
        />
      )}

      <div className="flex-1 min-w-0 space-y-2">
        <div className="flex items-start justify-between gap-2">
          <div>
            <h3 className="text-lg font-semibold text-slate-900">{product.name}</h3>
            <p className="text-xs font-mono text-slate-500">SKU: {product.sku}</p>
          </div>
          <span className="text-lg font-bold text-slate-900">${product.price.toFixed(2)}</span>
        </div>

        {product.description && (
          <p className="text-sm text-slate-600">{product.description}</p>
        )}

        <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
          <span
            className={`text-xs font-medium px-2.5 py-1 rounded-full ${
              inStock ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'
            }`}
          >
            {inStock ? `In Stock (${product.stock_quantity} available)` : 'Out of Stock'}
          </span>

          {inStock && (
            <div className="flex items-center gap-2">
              <div className="flex items-center border border-slate-300 rounded-lg overflow-hidden">
                <button
                  type="button"
                  onClick={() => setQuantity((q) => Math.max(1, q - 1))}
                  className="px-2.5 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-100 cursor-pointer"
                >
                  -
                </button>
                <input
                  type="number"
                  min={1}
                  max={product.stock_quantity}
                  value={quantity}
                  onChange={(e) => {
                    const val = parseInt(e.target.value, 10);
                    if (!Number.isNaN(val)) {
                      setQuantity(Math.min(product.stock_quantity, Math.max(1, val)));
                    }
                  }}
                  className="w-12 text-center text-sm py-1.5 focus:outline-none"
                />
                <button
                  type="button"
                  onClick={() => setQuantity((q) => Math.min(product.stock_quantity, q + 1))}
                  className="px-2.5 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-100 cursor-pointer"
                >
                  +
                </button>
              </div>

              <button
                type="button"
                disabled={adding}
                onClick={() => void handleAdd()}
                className="rounded-lg bg-slate-900 text-white px-4 py-1.5 text-sm font-medium hover:bg-slate-800 disabled:opacity-50 cursor-pointer"
              >
                {adding ? 'Adding...' : 'Add to Cart'}
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
