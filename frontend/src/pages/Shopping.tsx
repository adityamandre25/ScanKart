import { useEffect, useState } from 'react';
import { Cart as CartComponent } from '../components/Cart';
import { ProductCard } from '../components/ProductCard';
import { QRScanner } from '../components/QRScanner';
import { api, CartResponse, Product, User } from '../services/api';

interface ShoppingProps {
  user: User;
  onLogout: () => void;
}

export function Shopping({ user, onLogout }: ShoppingProps) {
  const [product, setProduct] = useState<Product | null>(null);
  const [scanError, setScanError] = useState('');
  const [cartError, setCartError] = useState('');
  const [lookingUp, setLookingUp] = useState(false);
  const [updatingCart, setUpdatingCart] = useState(false);
  const [cart, setCart] = useState<CartResponse>({ items: [], final_amount: 0 });

  useEffect(() => {
    void api.getCart().then(setCart).catch(() => {});
  }, []);

  const handleScan = async (sku: string) => {
    setScanError('');
    setCartError('');
    setLookingUp(true);
    try {
      const found = await api.getProductBySKU(sku);
      setProduct(found);
    } catch (err) {
      setProduct(null);
      setScanError(err instanceof Error ? err.message : 'Product not found');
    } finally {
      setLookingUp(false);
    }
  };

  const handleAddToCart = async (sku: string, quantity: number) => {
    setCartError('');
    setUpdatingCart(true);
    try {
      const updated = await api.addToCart(sku, quantity);
      setCart(updated);
    } catch (err) {
      setCartError(err instanceof Error ? err.message : 'Failed to add to cart');
    } finally {
      setUpdatingCart(false);
    }
  };

  const handleUpdateQuantity = async (sku: string, quantity: number) => {
    setCartError('');
    setUpdatingCart(true);
    try {
      const updated = await api.updateCartItem(sku, quantity);
      setCart(updated);
    } catch (err) {
      setCartError(err instanceof Error ? err.message : 'Failed to update cart');
    } finally {
      setUpdatingCart(false);
    }
  };

  const handleRemoveItem = async (sku: string) => {
    setCartError('');
    setUpdatingCart(true);
    try {
      const updated = await api.removeCartItem(sku);
      setCart(updated);
    } catch (err) {
      setCartError(err instanceof Error ? err.message : 'Failed to remove item');
    } finally {
      setUpdatingCart(false);
    }
  };

  const handleRefreshTotal = async () => {
    setCartError('');
    setUpdatingCart(true);
    try {
      const updated = await api.getCartTotal();
      setCart(updated);
    } catch (err) {
      setCartError(err instanceof Error ? err.message : 'Failed to calculate bill');
    } finally {
      setUpdatingCart(false);
    }
  };

  const handleLogout = async () => {
    await api.logout().catch(() => {});
    onLogout();
  };

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="bg-white border-b border-slate-200">
        <div className="max-w-3xl mx-auto px-4 py-3 flex items-center justify-between">
          <h1 className="text-lg font-bold text-slate-900">ScanKart</h1>
          <div className="flex items-center gap-3">
            <span className="text-sm text-slate-600">
              Signed in as <strong className="text-slate-900">{user.username}</strong>
            </span>
            <button
              type="button"
              onClick={() => void handleLogout()}
              className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 cursor-pointer"
            >
              Logout
            </button>
          </div>
        </div>
      </header>

      <main className="max-w-3xl mx-auto px-4 py-6 space-y-5">
        <QRScanner onScan={(sku) => void handleScan(sku)} loading={lookingUp} />

        {scanError && (
          <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {scanError}
          </div>
        )}

        {product && (
          <ProductCard
            product={product}
            onAddToCart={handleAddToCart}
            adding={updatingCart}
          />
        )}

        {cartError && (
          <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {cartError}
          </div>
        )}

        <CartComponent
          cart={cart}
          onUpdateQuantity={handleUpdateQuantity}
          onRemoveItem={handleRemoveItem}
          onRefreshTotal={handleRefreshTotal}
          updating={updatingCart}
        />
      </main>
    </div>
  );
}
