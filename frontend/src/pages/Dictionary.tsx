import {Link} from "react-router";

function Dictionary() {
  return (
    <div>
      <h1>辞書ページ</h1>
      <p>ここにユーザー辞書を表示します。</p>
      <Link to="/">翻訳</Link>
    </div>
  );
}

export default Dictionary;