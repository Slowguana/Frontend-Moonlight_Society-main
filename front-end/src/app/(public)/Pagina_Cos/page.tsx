"use client";
import { useAuth } from "@/components/all/AuthContext";
import { useCart } from "@/components/public/CartContext";


export default function ElementeCos() {
    
    const { cart, handleRemoveFromCart, handleAddOneToCart, handleRemoveAll } = useCart();
    const { user } = useAuth();   // ✅ <-- this gives you user
    // (quantities can stay if you actually need it)
    console.log("Cart lenght:", cart.length);
    return (
  <div>
    {/* Login message + Cart rendering */}
    {user ? (
      <>

        {cart.length > 0 ? (
          <div className="mt-6">
            <h3 className="font-bold text-lg">Shopping Cart</h3>

            {cart.map((item) => (
              <div key={item.id} className="flex justify-between border p-2 rounded">
                <span>
                  {item.type} x {item.quantity}
                </span>
                <span>${item.price * item.quantity}</span>

                <div>
                  <button
                    onClick={() => handleRemoveFromCart(item,user.uid!)}
                    className="px-2 py-1 border rounded"
                    disabled={item.quantity === 0}
                  >
                    -
                  </button>

                  <button
                    onClick={() => handleAddOneToCart(item,user.uid!)}
                    className="px-2 py-1 border rounded"
                  >
                    +
                  </button>
                </div>
              </div>
            ))}

            <p className="mt-2 font-semibold">
              Total: ${cart.reduce((sum, item) => sum + item.price * item.quantity, 0)}
            </p>

            <button
              type="button"
              onClick={() => handleRemoveAll(user.uid!)}
              className="px-4 py-2 border rounded mt-4"
            >
              Clear All
            </button>
            <button
              type="button"
              //onClick={() => handleRemoveAll(user.uid!)}
              className="px-4 py-2 border rounded mt-4"
            >
              Buy
            </button>
          </div>
        ) : (
          <p>Nothing in cart</p>
        )}
      </>
    ) : (
      <p>You are not logged in ❌</p>
    )}
  </div>
);

}
