import { useEffect, useState } from "react";
import api from '../services/api'


function Dashboard() {
    const [summary, setSummary] = useState(null);
    const [transactions, setTransactions] = useState([]);
    const [isLoading, setIsLoading] = useState(true)

    const formatRupiah = (number) => {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            minimumFractionDigits: 0,
        }).format(number);
    };

    const fetchSummary = async () => {
        try {
            const responseSummary = await api.get('/transactions/summary');
            setSummary(responseSummary.data.data);

            const responseTransactions = await api.get('/transactions');
            setTransactions(responseTransactions.data.data);
        } catch (error) {
            console.error("Gagal mengambil data:", error);
        } finally {
            setIsLoading(false)
        }
    };

    useEffect(() => {
        fetchSummary();
    }, []);

    return (
        <div className="max-w-4xl mx-auto p-6 font-sans">
            <h1 className="text-3xl font-bold text-center text-gray-800 mb-8">
                Expense Tracker Dashboard
            </h1>
            
            {isLoading ? (
                <p className="text-center text-gray-500 animate-pulse">Mengambil data dari server...</p>
            ) : summary ? (
                <div className="flex flex-col md:flex-row gap-6 justify-center mt-8">
                    {/* Card Pemasukan */}
                    <div className="p-6 border border-green-200 rounded-xl min-w-[250px] text-center bg-green-50 shadow-sm transition hover:shadow-md">
                        <h3 className="text-lg font-medium text-green-700 mb-2">Total Pemasukan</h3>
                        <h2 className="text-2xl font-bold text-green-900">{formatRupiah(summary.total_income)}</h2>
                    </div>

                    {/* Card Pengeluaran */}
                    <div className="p-6 border border-red-200 rounded-xl min-w-[250px] text-center bg-red-50 shadow-sm transition hover:shadow-md">
                        <h3 className="text-lg font-medium text-red-700 mb-2">Total Pengeluaran</h3>
                        <h2 className="text-2xl font-bold text-red-900">{formatRupiah(summary.total_outcome)}</h2>
                    </div>

                    {/* Card Saldo */}
                    <div className="p-6 border border-blue-300 rounded-xl min-w-[250px] text-center bg-blue-100 shadow-md transition hover:shadow-lg">
                        <h3 className="text-lg font-medium text-blue-800 mb-2">Saldo Saat Ini</h3>
                        <h2 className="text-3xl font-extrabold text-blue-900">{formatRupiah(summary.balance)}</h2>
                    </div>
                </div>
            ) : (
                <p className="text-center text-gray-500">Belum ada data transaksi.</p>
            )}

            <div className="mt-12">
                <h2 className="text-xl font-bold text-gray-800 mb-4">Riwayat Transaksi</h2>
                <div className="bg-white shadow-md rounded-lg overflow-hidden">
                    <table className="min-w-full text-left border-collapse">
                        <thead className="bg-gray-100">
                            <tr>
                                <th className="py-3 px-4 border-b">Tanggal</th>
                                <th className="py-3 px-4 border-b">Kategori</th>
                                <th className="py-3 px-4 border-b">Keterangan</th>
                                <th className="py-3 px-4 border-b">Tipe</th>
                                <th className="py-3 px-4 border-b">Jumlah</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-200">
                            {transactions.map((trx) => (
                                <tr key={trx.id} className="hover:bg-gray-50 transition-colors duration-200">
                                    <td className="py-3 px-4 text-sm text-gray-700">
                                        {new Date(trx.date).toLocaleDateString('id-ID')}
                                    </td>
                                    <td className="py-3 px-4 text-sm text-gray-700">
                                        <span className="bg-gray-100 text-gray-800 text-xs px-2 py-1 rounded-full border border-gray-300">
                                            {trx.category}
                                        </span>
                                    </td>
                                    <td className="py-3 px-4 text-sm text-gray-600 truncate max-w-[200px]">
                                        {trx.description || '-'}
                                    </td>
                                    <td className="py-3 px-4 text-sm">
                                        <span className={`font-semibold ${trx.type === 'pemasukan' ? 'text-green-600' : 'text-red-600'}`}>
                                            {trx.type.charAt(0).toUpperCase() + trx.type.slice(1)}
                                        </span>
                                    </td>
                                    <td className={`py-3 px-4 text-sm font-bold ${trx.type === 'pemasukan' ? 'text-green-600' : 'text-red-600'}`}>
                                        {trx.type === 'pemasukan' ? '+' : '-'}{formatRupiah(trx.amount)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>

                </div>
            </div>
        </div>
    );
};

export default Dashboard;