export default function Spinner({ show }: { show: boolean }) {
  if (!show) return null
  return (
    <>
      {' '}
      <span className="spinner-grow spinner-grow-sm text-secondary" role="status" aria-label="読み込み中" />
    </>
  )
}
