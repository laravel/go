import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import type { Todo } from '../../types/todo';

interface Props {
    todo: Todo;
}

export default function Edit({ todo }: Props) {
    const { data, setData, put, processing, errors } = useForm({
        title: todo.title,
        done: todo.done,
    });

    function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        put(`/todos/${todo.id}`);
    }

    return (
        <>
            <Head title="编辑待办" />

            <div className="flex min-h-screen flex-col items-center bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="w-full max-w-xl">
                    <header className="mb-6">
                        <h1 className="text-xl font-medium">编辑待办</h1>
                        <p className="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">
                            修改标题或完成状态，保存后回到列表。
                        </p>
                    </header>

                    <form
                        onSubmit={save}
                        className="flex flex-col gap-4 rounded-lg bg-white p-4 shadow-[inset_0px_0px_0px_1px_rgba(26,26,0,0.16)] dark:bg-[#161615] dark:shadow-[inset_0px_0px_0px_1px_#fffaed2d]"
                    >
                        <label className="flex flex-col gap-2 text-sm">
                            标题
                            <input
                                type="text"
                                value={data.title}
                                onChange={(event) => setData('title', event.target.value)}
                                className="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm outline-none focus:border-gray-900 dark:border-[#3E3E3A] dark:bg-[#161615]"
                            />
                        </label>
                        {errors.title && <p className="text-sm text-red-600">{errors.title}</p>}

                        <label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={data.done}
                                onChange={(event) => setData('done', event.target.checked)}
                                className="h-4 w-4 accent-[#1b1b18]"
                            />
                            已完成
                        </label>

                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md border border-black bg-[#1b1b18] px-4 py-2 text-sm text-white disabled:opacity-50 dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
                            >
                                保存
                            </button>
                            <Link
                                href="/todos"
                                className="text-sm text-[#706f6c] underline underline-offset-4 hover:text-black dark:text-[#A1A09A] dark:hover:text-white"
                            >
                                取消
                            </Link>
                        </div>
                    </form>
                </main>
            </div>
        </>
    );
}
