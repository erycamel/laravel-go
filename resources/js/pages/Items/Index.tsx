import { FormEvent, useState } from 'react';
import { router, useForm } from '@inertiajs/react';

interface Item {
    id: number;
    name: string;
    quantity: number;
    is_checked: boolean;
}

interface Props {
    items: Item[];
}

export default function Index({ items }: Props) {
    const { data, setData, post, processing, errors, reset } = useForm({
        name: '',
        quantity: 1,
    });

    const [editingId, setEditingId] = useState<number | null>(null);
    const [editName, setEditName] = useState('');
    const [editQuantity, setEditQuantity] = useState(1);
    const [editErrors, setEditErrors] = useState<Record<string, string>>({});

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        post('/items', {
            onSuccess: () => reset(),
        });
    }

    function toggleCheck(item: Item) {
        router.put(`/items/${item.id}`, {
            name: item.name,
            quantity: item.quantity,
            is_checked: !item.is_checked,
        });
    }

    function startEdit(item: Item) {
        setEditingId(item.id);
        setEditName(item.name);
        setEditQuantity(item.quantity);
        setEditErrors({});
    }

    function cancelEdit() {
        setEditingId(null);
        setEditErrors({});
    }

    function saveEdit(e: FormEvent, item: Item) {
        e.preventDefault();
        router.put(
            `/items/${item.id}`,
            {
                name: editName,
                quantity: editQuantity,
                is_checked: item.is_checked,
            },
            {
                onSuccess: () => setEditingId(null),
                onError: (errs) => setEditErrors(errs),
            },
        );
    }

    function handleDelete(item: Item) {
        if (window.confirm(`Hapus "${item.name}"?`)) {
            router.delete(`/items/${item.id}`);
        }
    }

    return (
        <div className="mx-auto max-w-xl p-6">
            <h1 className="mb-4 text-2xl font-bold">Daftar Barang Kos</h1>

            <form onSubmit={handleSubmit} className="mb-2 flex gap-2">
                <input
                    type="text"
                    placeholder="Nama barang (mis. Galon)"
                    value={data.name}
                    onChange={(e) => setData('name', e.target.value)}
                    className="flex-1 rounded border px-3 py-2"
                />
                <input
                    type="number"
                    min={1}
                    value={data.quantity}
                    onChange={(e) => setData('quantity', Number(e.target.value))}
                    className="w-20 rounded border px-3 py-2"
                />
                <button
                    type="submit"
                    disabled={processing}
                    className="rounded bg-black px-4 py-2 text-white disabled:opacity-50"
                >
                    Tambah
                </button>
            </form>

            {(errors.name || errors.quantity) && (
                <p className="mb-4 text-sm text-red-600">
                    {errors.name ?? errors.quantity}
                </p>
            )}

            <ul className="mt-4 space-y-2">
                {items.map((item) => (
                    <li key={item.id} className="rounded border p-3">
                        {editingId === item.id ? (
                            <form
                                onSubmit={(e) => saveEdit(e, item)}
                                className="flex flex-wrap items-center gap-2"
                            >
                                <input
                                    type="text"
                                    value={editName}
                                    onChange={(e) => setEditName(e.target.value)}
                                    className="flex-1 rounded border px-2 py-1"
                                />
                                <input
                                    type="number"
                                    min={1}
                                    value={editQuantity}
                                    onChange={(e) => setEditQuantity(Number(e.target.value))}
                                    className="w-20 rounded border px-2 py-1"
                                />
                                <button
                                    type="submit"
                                    className="rounded bg-blue-600 px-3 py-1 text-sm text-white"
                                >
                                    Simpan
                                </button>
                                <button
                                    type="button"
                                    onClick={cancelEdit}
                                    className="text-sm text-gray-500 hover:underline"
                                >
                                    Batal
                                </button>
                                {(editErrors.name || editErrors.quantity) && (
                                    <p className="w-full text-sm text-red-600">
                                        {editErrors.name ?? editErrors.quantity}
                                    </p>
                                )}
                            </form>
                        ) : (
                            <div className="flex items-center justify-between">
                                <label className="flex items-center gap-3">
                                    <input
                                        type="checkbox"
                                        checked={item.is_checked}
                                        onChange={() => toggleCheck(item)}
                                    />
                                    <span className={item.is_checked ? 'line-through text-gray-400' : ''}>
                                        {item.name} ({item.quantity})
                                    </span>
                                </label>
                                <div className="flex items-center gap-3">
                                    <button
                                        type="button"
                                        onClick={() => startEdit(item)}
                                        className="text-sm text-blue-600 hover:underline"
                                    >
                                        Edit
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => handleDelete(item)}
                                        className="text-sm text-red-600 hover:underline"
                                    >
                                        Hapus
                                    </button>
                                </div>
                            </div>
                        )}
                    </li>
                ))}
            </ul>
        </div>
    );
}