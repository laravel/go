import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import type { Todo } from '../../types/todo';

interface Props {
    todos: Todo[];
}

export default function Index({ todos }: Props) {
    const { toast } = usePage().flash;
    const { data, setData, post, processing, errors, reset } = useForm({ title: '' });

    function create(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/todos', { onSuccess: () => reset() });
    }

    function toggle(todo: Todo) {
        router.put(`/todos/${todo.id}`, { title: todo.title, done: !todo.done }, { preserveScroll: true });
    }

    function destroy(todo: Todo) {
        if (window.confirm(`删除「${todo.title}」？`)) {
            router.delete(`/todos/${todo.id}`, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="待办事项" />

            <div className="flex min-h-screen flex-col items-center bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="w-full max-w-xl">
                    <header className="mb-6">
                        <h1 className="text-xl font-medium">待办事项</h1>
                        <p className="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">
                            一个用 Inertia + Laravel for Go 实现的 CRUD 示例。
                        </p>
                    </header>

                    {typeof toast === 'string' && (
                        <div
                            role="status"
                            className="mb-4 rounded-md border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-800"
                        >
                            {toast}
                        </div>
                    )}

                    <form onSubmit={create} className="mb-4 flex gap-2">
                        <input
                            type="text"
                            value={data.title}
                            onChange={(event) => setData('title', event.target.value)}
                            placeholder="想做点什么？"
                            className="flex-1 rounded-md border border-gray-300 bg-white px-3 py-2 text-sm outline-none focus:border-gray-900 dark:border-[#3E3E3A] dark:bg-[#161615]"
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md border border-black bg-[#1b1b18] px-4 py-2 text-sm text-white disabled:opacity-50 dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
                        >
                            添加
                        </button>
                    </form>

                    {errors.title && <p className="mb-4 text-sm text-red-600">{errors.title}</p>}

                    {todos.length === 0 ? (
                        <p className="rounded-lg border border-dashed border-gray-300 px-4 py-8 text-center text-sm text-[#706f6c] dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                            还没有待办，先添加一条吧。
                        </p>
                    ) : (
                        <ul className="flex flex-col gap-2">
                            {todos.map((todo) => (
                                <li
                                    key={todo.id}
                                    className="flex items-center gap-3 rounded-lg bg-white px-4 py-3 shadow-[inset_0px_0px_0px_1px_rgba(26,26,0,0.16)] dark:bg-[#161615] dark:shadow-[inset_0px_0px_0px_1px_#fffaed2d]"
                                >
                                    <input
                                        type="checkbox"
                                        checked={todo.done}
                                        onChange={() => toggle(todo)}
                                        aria-label={`标记「${todo.title}」为${todo.done ? '未完成' : '已完成'}`}
                                        className="h-4 w-4 accent-[#1b1b18]"
                                    />
                                    <span
                                        className={
                                            todo.done
                                                ? 'flex-1 text-sm text-[#706f6c] line-through dark:text-[#A1A09A]'
                                                : 'flex-1 text-sm'
                                        }
                                    >
                                        {todo.title}
                                    </span>
                                    <Link
                                        href={`/todos/${todo.id}/edit`}
                                        className="text-sm text-[#706f6c] underline underline-offset-4 hover:text-black dark:text-[#A1A09A] dark:hover:text-white"
                                    >
                                        编辑
                                    </Link>
                                    <button
                                        type="button"
                                        onClick={() => destroy(todo)}
                                        className="text-sm text-red-600 hover:text-red-700"
                                    >
                                        删除
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </main>
            </div>
        </>
    );
}
