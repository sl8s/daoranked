import { debugPrint, NetworkException } from "smvp_typescript";

async function requestToUrlAPIFreeDeeplComV2TranslateTest(): Promise<void> {
    const response = await fetch("https://api-free.deepl.com/v2/translate",{
        method: "POST",
        headers: { 
            "Content-Type" : "application/json",
            "Authorization" : process.env.TOKEN_FROM_API_FREE_DEEPL_COM ?? ""
        },
        body: JSON.stringify({
            "text" : ["Hello", "Bye"],
            "target_lang" : "de"
        })
    });
    if(response.status !== 200) {
        throw NetworkException.fromSourceAndKeyAndStatusCode(
            "requestToUrlAPIFreeDeeplComV2TranslateTest",
            response.status.toString(),
            response.status);
    }
    const responseString = await response.text();
    debugPrint("Data: " + responseString);
}

requestToUrlAPIFreeDeeplComV2TranslateTest();