function analyze(){

let code = document.getElementById("code").value;

fetch("/analyze",{
method:"POST",
body:code
})
.then(r=>r.text())
.then(data=>{
document.getElementById("result").innerText=data;
})

}