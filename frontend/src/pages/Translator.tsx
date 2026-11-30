import {Link} from "react-router";
import {useState} from "react";

function Translator() {
  const [goResponse, setGoResponse] = useState("");
  const [inputText, setInputText] = useState("");

//   async function response(){
//     const response = await fetch("http://localhost:8080/api/main");
//     const responseBody = await response.text();
//     setGoResponse(responseBody);
//   };

  async function handlePost(textBody: string){
    const response = await fetch("http://localhost:8080/api/main", {
      method: "POST",
      headers: {
        "Content-Type": "text/plain",
      },
      body: textBody
    });
    const responseBody = await response.text()
    setGoResponse(responseBody);
  };
  return (
    <div>
        <h1>Plamo翻訳</h1>
        <div>
            <p>ここに翻訳内容を入力</p>
            <textarea value={inputText} onChange={(e) => setInputText(e.target.value)}>
            </textarea>
            <input type="submit" value="翻訳" onClick = {() => handlePost(inputText)}></input>
        </div>
        <p>翻訳結果<br/>{goResponse}</p>
        <div>
            <Link to="/dictionary">ユーザ辞書</Link>
        </div>
    </div>
  )
}
export default Translator