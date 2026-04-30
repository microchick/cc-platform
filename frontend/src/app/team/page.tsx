'use client'

import { useState, useEffect } from 'react'
import api from '@/lib/api'

export default function TeamPage() {
  const [teamTree, setTeamTree] = useState<any>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    fetchTeamTree()
  }, [])

  const fetchTeamTree = async () => {
    setLoading(true)
    try {
      const res = await api.get('/team/tree')
      if (res.data.code === 0) {
        setTeamTree(res.data.data)
      }
    } catch (err: any) {
      setError(err.response?.data?.message || '获取团队信息失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="min-h-screen p-8">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-3xl font-bold mb-6">我的团队</h1>

        {error && (
          <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
            {error}
          </div>
        )}

        {loading ? (
          <p>加载中...</p>
        ) : teamTree ? (
          <div className="bg-white rounded-lg shadow p-6">
            <div className="mb-4">
              <p><span className="text-gray-600">我的位置ID：</span>{teamTree.position_id}</p>
              <p><span className="text-gray-600">当前等级：</span>L{teamTree.level}</p>
            </div>

            <h2 className="text-xl font-semibold mb-4">下级成员</h2>
            {teamTree.children && teamTree.children.length > 0 ? (
              <div className="space-y-2">
                {teamTree.children.map((child: any) => (
                  <div key={child.position_id} className="border rounded p-4">
                    <p><span className="text-gray-600">位置ID：</span>{child.position_id}</p>
                    <p><span className="text-gray-600">用户ID：</span>{child.user_id}</p>
                    <p><span className="text-gray-600">等级：</span>L{child.level}</p>
                    <p><span className="text-gray-600">状态：</span>{child.status}</p>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-gray-500">暂无下级成员</p>
            )}
          </div>
        ) : null}
      </div>
    </main>
  )
}
