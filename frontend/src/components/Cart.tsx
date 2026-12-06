import { CartResponse } from '../services/api';

interface CartProps {
  cart: CartResponse;
  onUpdateQuantity: (sku: string, quantity: number) => Promise<void>;
  onRemoveItem: (sku: string) => Promise<void>;
  onRefreshTotal: () => Promise<void>;
  updating?: boolean;
}

export function Cart({
  cart,
  onUpdateQuantity,
  onRemoveItem,
  onRefreshTotal,
  updating,
}: CartProps) {
  return (
    <div className="bg-white rounded-xl border border-slate-200 p-4 sm:p-5 space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-base font-semibold text-slate-900">Shopping Cart &amp; Final Bill</h2>
        {cart.items.length > 0 && (
          <button
            type="button"
            disabled={updating}
            onClick={() => void onRefreshTotal()}
            className="text-xs font-medium text-slate-600 hover:text-slate-900 underline cursor-pointer"
          >
            Recalculate Bill
          </button>
        )}
      </div>

      {cart.items.length === 0 ? (
        <p className="text-sm text-slate-500 py-4 text-center">
          Your cart is empty. Scan a product QR code to add items.
        </p>
      ) : (
        <>
          <div className="overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead>
                <tr className="border-b border-slate-200 text-slate-500 text-xs uppercase">
                  <th className="py-2 pr-3 font-medium">Product</th>
                  <th className="py-2 px-2 font-medium text-right">Quantity</th>
                  <th className="py-2 px-2 font-medium text-right">Unit Price</th>
                  <th className="py-2 pl-2 font-medium text-right">Total</th>
                  <th className="py-2 pl-2"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {cart.items.map((item) => (
                  <tr key={item.sku}>
                    <td className="py-3 pr-3">
                      <div className="font-medium text-slate-900">{item.name}</div>
                      <div className="text-xs font-mono text-slate-400">{item.sku}</div>
                    </td>
                    <td className="py-3 px-2 text-right">
                      <div className="inline-flex items-center border border-slate-300 rounded-md overflow-hidden">
                        <button
                          type="button"
                          disabled={updating}
                          onClick={() => void onUpdateQuantity(item.sku, item.quantity - 1)}
                          className="px-2 py-0.5 text-slate-700 hover:bg-slate-100 cursor-pointer"
                        >
                          -
                        </button>
                        <span className="px-2.5 py-0.5 text-slate-900 font-medium">
                          {item.quantity}
                        </span>
                        <button
                          type="button"
                          disabled={updating || item.quantity >= item.stock_quantity}
                          onClick={() => void onUpdateQuantity(item.sku, item.quantity + 1)}
                          className="px-2 py-0.5 text-slate-700 hover:bg-slate-100 disabled:opacity-40 cursor-pointer"
                        >
                          +
                        </button>
                      </div>
                    </td>
                    <td className="py-3 px-2 text-right text-slate-700">
                      ${item.unit_price.toFixed(2)}
                    </td>
                    <td className="py-3 pl-2 text-right font-semibold text-slate-900">
                      ${item.item_total.toFixed(2)}
                    </td>
                    <td className="py-3 pl-2 text-right">
                      <button
                        type="button"
                        disabled={updating}
                        onClick={() => void onRemoveItem(item.sku)}
                        className="text-xs text-red-600 hover:text-red-800 font-medium cursor-pointer"
                      >
                        Remove
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="border-t border-slate-200 pt-4 flex items-center justify-between">
            <span className="text-sm font-medium text-slate-600">Final Payable Amount</span>
            <span className="text-2xl font-bold text-slate-900">
              ${cart.final_amount.toFixed(2)}
            </span>
          </div>
        </>
      )}
    </div>
  );
}
