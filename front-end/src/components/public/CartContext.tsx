// CartContext.tsx
'use client'
import { createContext, useContext, useState, useEffect, ReactNode } from "react";
import { Ticket, TicketParams } from "../all/Types/typesEvenimente";
import { EraseCart, useAddOne, useRemoveTickets, useReserveTickets } from "./APIs/Mutatii/CartPost";
import { useAuth } from "../all/AuthContext";
import { clear } from "console";

interface CartItem extends Ticket {
  quantity: number;
  eventName: string;
}

interface CartContextType {
  cart: CartItem[];
  handleAddToCart: (ticket: TicketParams[], userId: string) => void;
  handleRemoveFromCart: (ticketToRemove: Ticket,userId:string) => void;
  handleAddOneToCart:(ticketToAdd:Ticket,userId:string)=>void;
  handleRemoveAll:(userId:string)=>void; 
}

const CartContext = createContext<CartContextType | undefined>(undefined);

export const 
CartProvider = ({ children }: { children: ReactNode }) => {
  
/*const testCart = [
      {
        id: "001",
        type:"Normal",
        price:1,
        eventID:"2",
        quantity: 2,
        eventName:"Concert"
      },
      {
        id: "002",
        type:"VIP",
        price:79.5,
        eventID:"2",
        quantity: 1,
        eventName:"Concert"
      },
      {
        id: "003",
        type:"Normal",
        price: 25.0,
        eventID:"1",
        quantity: 3,
        eventName:"Party"
      },
      {
        id: "004",
        type:"VIP",
        price: 25.0,
        eventID:"1",
        quantity: 5,
        eventName:"Party"
      },
    ];*/
  //const [cart, setCart] = useState<CartItem[]>(testCart) 
  const [cart, setCart] = useState<CartItem[]>([]);
  // Save cart to localStorage whenever it changes


// Load cart from localStorage on mount
useEffect(() => {
  const savedCart = localStorage.getItem("cart");
  if (savedCart) {
    try {
      const parsedCart = JSON.parse(savedCart);
      if (parsedCart.length > 0) {
        setCart(parsedCart);
        console.log("Cart loaded from localStorage:", parsedCart);
      }
    } catch (err) {
      console.error("Failed to parse cart from localStorage", err);
      // If parsing fails, use testCart as fallback
      //setCart(testCart);
    }
  } else {
    // No saved cart, use testCart for testing
    //setCart(testCart);
  }
}, []); // Empty dependency array - runs once on mount

// Save cart to localStorage whenever it changes
useEffect(() => {
  const savedCart = localStorage.getItem("cart");
  const currentCartString = JSON.stringify(cart);
  
  // Check if cart has changed
  if (savedCart !== currentCartString) {
    if (cart.length > 0) {
      localStorage.setItem("cart", currentCartString);
      console.log("Cart updated in localStorage");
    } else {
      localStorage.removeItem("cart");
      console.log("Cart cleared from localStorage");
    }
  }
}, [cart]);

const clearCart=EraseCart();
const reserveTickets = useReserveTickets();
const removeOne=useRemoveTickets();
const addOne=useAddOne();
//Add one ticket to cart
const handleAddOneToCart=(ticketToAdd:Ticket, userId:string)=>{
 //The mutation to add one ticket to the backend cart
  addOne.mutate({
  bilet: ticketToAdd,
  userid: userId
});
//Update the local cart state
  setCart((prev) => {
  return prev.map(item =>
    item.id === ticketToAdd.id
      ? { ...item, quantity: item.quantity + 1 }
      : item
  );
});
}

const handleAddToCart = (ticketsToAdd: TicketParams[], userId: string) => {
   // The mutation to add tickets to the backend cart
  reserveTickets.mutate({
    bilete: ticketsToAdd,
    userid: userId,
  });
  // Update the local cart state
  setCart((prev) => {
    const updatedCart = [...prev];

    ticketsToAdd.forEach((ticketParam) => {
      const { bilet, cantitate,eventName } = ticketParam;
      const existing = updatedCart.find((item) => item.id === bilet.id);

      if (existing) {
        // Increase quantity if ticket already in cart
        existing.quantity += cantitate;
      } else {
        // Add new ticket with quantity
        updatedCart.push({ ...bilet, quantity: cantitate,eventName });
      }
    });

    return updatedCart;
  });
};


  
const handleRemoveAll=(userId:string)=>{


  // The mutation to clear the backend cart
  clearCart.mutate({userid: userId});
  // Clear the local cart state
  setCart([]);
  localStorage.removeItem("cart");
}



const handleRemoveFromCart = (ticketToRemove: Ticket,userId:string) => {

// The mutation to remove one ticket from the backend cart
  removeOne.mutate({
    bilet: ticketToRemove,
    userid: userId,
  });
  // Update the local cart state
  setCart((prev) => {
  return prev.map(item =>
    item.id === ticketToRemove.id
      ? { ...item, quantity: item.quantity - 1 }
      : item
  );
});
};

  

  return (
    <CartContext.Provider value={{ cart, handleAddToCart, handleRemoveFromCart,handleAddOneToCart , handleRemoveAll }}>
      {children}
    </CartContext.Provider>
  );
};

// Custom hook
export const useCart = () => {
  const context = useContext(CartContext);
  if (!context) throw new Error("useCart must be used within a CartProvider");
  return context;
};
