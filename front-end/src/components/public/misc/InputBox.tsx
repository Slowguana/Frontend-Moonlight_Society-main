"use client";
import { useState } from "react";

interface InputBoxProps {
  label?: string;
  placeholder?: string;
  onChange?: (value: string) => void;
  defaultValue?: string;
}

export default function InputBox({ label, placeholder, onChange, defaultValue = "" }: InputBoxProps) {
  const [value, setValue] = useState(defaultValue);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const newValue = e.target.value;
    setValue(newValue);
    onChange?.(newValue); // trigger callback if provided
  };

  return (
    <div className="flex flex-col gap-1 w-full max-w-sm">
      {label && <label className="font-medium text-gray-700">{label}</label>}
      <input
        type="text"
        value={value}
        placeholder={placeholder}
        onChange={handleChange}
        className="border border-gray-300 rounded-xl px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500"
      />
    </div>
  );
}
