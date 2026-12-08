#include <httplib.h>
#include <sstream>
#include <string>

int main() {
    httplib::Server server;
    server.Post("/count", [](const httplib::Request &req, httplib::Response &res) {
        std::istringstream input(req.body);
        std::string word;
        int words = 0;
        // It reads every word, from whitespace to whitespace
        while (input >> word) {
            ++words;
        }
        res.set_content("{\"words\":" + std::to_string(words) + "}", "application/json");
    });
    server.listen("0.0.0.0", 8081);
    return 0;
}
