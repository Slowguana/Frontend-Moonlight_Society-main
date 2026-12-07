"use client";
import { useAuth } from "@/components/all/AuthContext";
import { useCart } from "@/components/public/CartContext";


export default function ElementeCos() {
    
    const { cart, handleRemoveFromCart, handleAddOneToCart, handleRemoveAll } = useCart();
    const { user } = useAuth();   // ✅ <-- this gives you user
    // (quantities can stay if you actually need it)
    console.log("Cart lenght:", cart.length);
    return (
  <div className="mx-auto max-w-2xl px-4 pb-16 pt-24">
  {/* Login message + Cart rendering */}
  {user ? (
    <>
      {cart.length > 0 ? (
        <div>
          <h3 className="mb-4 bg-linear-to-r from-sky-400 via-indigo-400 to-purple-400 bg-clip-text text-2xl font-bold text-transparent">
            Shopping Cart
          </h3>

          <div className="space-y-3">
            {cart.map((item) => (
              <div
                key={item.id}
                className="flex items-center justify-between gap-3 rounded-xl border border-white/10 bg-white/5 p-4 backdrop-blur-sm"
              >
                <span className="text-white">
                  {item.type} x {item.quantity}
                </span>
                <span className="text-sky-300">${item.price * item.quantity}</span>

                <div className="flex gap-2">
                  <button
                    onClick={() => handleRemoveFromCart(item, user.uid!)}
                    className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-40"
                    disabled={item.quantity === 0}
                  >
                    -
                  </button>

                  <button
                    onClick={() => handleAddOneToCart(item, user.uid!)}
                    className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10"
                  >
                    +
                  </button>
                </div>
              </div>
            ))}
          </div>

          <p className="mt-4 text-lg font-semibold text-white">
            Total: ${cart.reduce((sum, item) => sum + item.price * item.quantity, 0)}
          </p>

          <div className="mt-4 flex gap-3">
            <button
              type="button"
              onClick={() => handleRemoveAll(user.uid!)}
              className="rounded-lg border border-white/20 px-4 py-2 text-white transition hover:bg-white/10"
            >
              Clear All
            </button>
            <button
              type="button"
              //onClick={() => handleRemoveAll(user.uid!)}
              className="rounded-lg bg-linear-to-r from-indigo-500 to-purple-500 px-4 py-2 font-medium text-white shadow-lg shadow-indigo-500/30 transition hover:from-indigo-400 hover:to-purple-400"
            >
              Buy
            </button>
          </div>
        </div>
      ) : (
        <p className="text-center text-indigo-100/70">Nothing in cart</p>
      )}
    </>
  ) : (
    <p className="text-center text-indigo-100/70">You are not logged in ❌</p>
  )}
</div>
);

}
