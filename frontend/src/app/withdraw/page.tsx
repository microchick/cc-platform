'use client'

import { useState } from 'react'
import api from '@/lib/api'

export default function WithdrawPage() {
  const [amount, setAmount] = useState('')
  const [pendingBenefitNo, setPendingBenefitNo] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<any>(null)
  const [error, setError] = useState('')

  const handleWithdraw = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const res = await api.post('/withdraw/apply', {
        amount: parseFloat(amount),
        pending_benefit_no: pendingBenefitNo || undefined,
      })

      if (res.data.code === 0) {
        setResult(res.data.data)
      } else {
        setError(res.data.message || '提现申请失败')
      }
    } catch (err: any) {
      setError(err.response?.data?.message || '网络错误')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="min-h-screen p-8">
      <div className="max-w-md mx-auto">
        <h1 className="text-3xl font-bold mb-6">提现申请</h1>

        {error && (
          <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
            {error}
          </div>
        )}

        {!result ? (
          <form onSubmit={handleWithdraw} className="bg-white rounded-lg shadow p-6">
            <div className="mb-4">
              <label className="block text-gray-700 mb-2">提现金额</label>
              <input
                type="number"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                className="w-full px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="请输入提现金额"
                required
              />
            </div>

            <div className="mb-6">
              <label className="block text-gray-700 mb-2">待提现收益编号（可选）</label>
              <input
                type="text"
                value={pendingBenefitNo}
                onChange={(e) => setPendingBenefitNo(e.target.value)}
                className="w-full px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="L5收益编号"
              />
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50"
            >
              {loading ? '提交中...' : '提交申请'}
            </button>
          </form>
        ) : (
          <div className="bg-white rounded-lg shadow p-6">
            <h2 className="text-xl font-semibold mb-4">申请结果</h2>
            <div className="space-y-2">
              <p><span className="text-gray-600">申请编号：</span>{result.request_no}</p>
              <p><span className="text-gray-600">申请金额：</span>¥{result.amount}</p>
              <p><span className="text-gray-600">手续费：</span>¥{result.fee_amount}</p>
              <p><span className="text-gray-600">押金扣除：</span>¥{result.deposit_amount}</p>
              <p><span className="text-gray-600">实际到账：</span>¥{result.actual_amount}</p>
              <p><span className="text-gray-600">状态：</span>{result.status}</p>
            </div>
            <button
              onClick={() => setResult(null)}
              className="mt-4 w-full bg-gray-600 text-white py-3 rounded-lg hover:bg-gray-700"
            >
              返回
            </button>
          </div>
        )}
      </div>
    </main>
  )
}
