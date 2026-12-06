function Label({ children }: { children: string }) {
  return <span className="badge text-body">{children}</span>
}

export default function Footer() {
  return (
    <div className="container-fluid">
      <div className="row bg-light mt-2">
        <div className="col-12">
          <Label>Developed by</Label> typewriter
          <br />
          <Label>Website</Label> <a href="https://www.nyamikan.net">にゃみかん (www.nyamikan.net)</a>
          <br />
          <Label>GitHub</Label> <a href="https://github.com/typewriter/zenrei">typewriter / zenrei</a>
        </div>
      </div>
      <div className="row bg-light pt-2 pb-2">
        <div className="col-12">
          <Label>ライセンス表示</Label>{' '}
          <a href="http://compling.hss.ntu.edu.sg/wnja/index.ja.html">
            Japanese Wordnet (1.1) © 2009-2011 NICT, 2012-2015 Francis Bond and 2016-2017 Francis Bond, Takayuki
            Kuribayashi
          </a>
        </div>
      </div>
    </div>
  )
}
