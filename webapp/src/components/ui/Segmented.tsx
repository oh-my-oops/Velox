// Segmented picks one of a few options.
export function Segmented<T>({
  options,
  value,
  onChange,
}: {
  options: { value: T; label: string }[]
  value: T
  onChange: (value: T) => void
}) {
  return (
    <div className="inline-flex max-w-full shrink-0 rounded-full bg-white/7 p-[3px]">
      {options.map((o) => (
        <button
          key={o.label}
          onClick={() => onChange(o.value)}
          aria-pressed={value === o.value}
          className={`h-7 whitespace-nowrap rounded-full px-3 text-xs font-semibold transition-colors ${
            value === o.value ? 'bg-white text-black' : 'text-fog-600 hover:text-white'
          }`}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}
