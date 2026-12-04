#include <onnxruntime_cxx_api.h>

#include <algorithm>
#include <chrono>
#include <cstdint>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

struct Arguments
{
    std::string model;
    std::string inputIds;
    std::string attentionMask;

    int64_t sequenceLength = 0;
};

Arguments ParseArguments(int argc, char* argv[])
{
    Arguments args;

    for (int i = 1; i < argc; ++i)
    {
        std::string option = argv[i];

        if (i + 1 >= argc)
            throw std::runtime_error(
                "Missing value for " + option
            );

        std::string value = argv[++i];

        if (option == "--model")
            args.model = value;

        else if (option == "--input-ids")
            args.inputIds = value;

        else if (option == "--attention-mask")
            args.attentionMask = value;

        else if (option == "--sequence-length")
            args.sequenceLength = std::stoll(value);

        else
            throw std::runtime_error(
                "Unknown argument: " + option
            );
    }

    if (args.model.empty() ||
        args.inputIds.empty() ||
        args.attentionMask.empty() ||
        args.sequenceLength <= 0 ||
        args.sequenceLength > 512)
    {
        throw std::runtime_error(
            "Usage: phi-inference-runner "
            "--model MODEL "
            "--input-ids FILE "
            "--attention-mask FILE "
            "--sequence-length N (1..512)"
        );
    }

    return args;
}

std::vector<int64_t> ReadInt64File(
    const std::string& path,
    size_t count)
{
    std::ifstream file(
        path,
        std::ios::binary | std::ios::ate
    );

    if (!file)
        throw std::runtime_error(
            "Cannot open input file: " + path
        );

    const auto size = file.tellg();

    if (size != static_cast<std::streamoff>(
        count * sizeof(int64_t)))
    {
        throw std::runtime_error(
            "Input file size mismatch: " + path
        );
    }

    std::vector<int64_t> data(count);

    file.seekg(0);

    file.read(
        reinterpret_cast<char*>(data.data()),
        static_cast<std::streamsize>(
            count * sizeof(int64_t)
        )
    );

    if (!file)
        throw std::runtime_error(
            "Failed to read input file: " + path
        );

    return data;
}

int main(int argc, char* argv[])
{
    try
    {
        Arguments args = ParseArguments(argc, argv);

        const auto start =
            std::chrono::steady_clock::now();

        Ort::Env env(
            ORT_LOGGING_LEVEL_WARNING,
            "phi-inference-runner"
        );

        Ort::SessionOptions options;

        options.SetIntraOpNumThreads(2);

        options.SetGraphOptimizationLevel(
            GraphOptimizationLevel::ORT_ENABLE_ALL
        );

        Ort::Session session(
            env,
            args.model.c_str(),
            options
        );

        if (session.GetInputCount() != 2 ||
            session.GetOutputCount() != 1)
        {
            throw std::runtime_error(
                "Expected 2 inputs and 1 output"
            );
        }

        const size_t length =
            static_cast<size_t>(args.sequenceLength);

        std::vector<int64_t> ids =
            ReadInt64File(args.inputIds, length);

        std::vector<int64_t> mask =
            ReadInt64File(args.attentionMask, length);

        std::vector<int64_t> shape = {
            1,
            args.sequenceLength
        };

        Ort::MemoryInfo memoryInfo =
            Ort::MemoryInfo::CreateCpu(
                OrtArenaAllocator,
                OrtMemTypeDefault
            );

        Ort::Value idsTensor =
            Ort::Value::CreateTensor<int64_t>(
                memoryInfo,
                ids.data(),
                ids.size(),
                shape.data(),
                shape.size()
            );

        Ort::Value maskTensor =
            Ort::Value::CreateTensor<int64_t>(
                memoryInfo,
                mask.data(),
                mask.size(),
                shape.data(),
                shape.size()
            );

        const char* inputNames[] = {
            "input_ids",
            "attention_mask"
        };

        const char* outputNames[] = {
            "logits"
        };

        std::vector<Ort::Value> inputTensors;
        inputTensors.push_back(std::move(idsTensor));
        inputTensors.push_back(std::move(maskTensor));

        const auto inferenceStart =
            std::chrono::steady_clock::now();

        auto outputs = session.Run(
            Ort::RunOptions{nullptr},
            inputNames,
            inputTensors.data(),
            inputTensors.size(),
            outputNames,
            1
        );

        const auto inferenceEnd =
            std::chrono::steady_clock::now();

        if (outputs.size() != 1 ||
            !outputs[0].IsTensor())
        {
            throw std::runtime_error(
                "Invalid ONNX output"
            );
        }

        auto outputInfo =
            outputs[0].GetTensorTypeAndShapeInfo();

        if (outputInfo.GetElementType() !=
            ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT)
        {
            throw std::runtime_error(
                "Expected float32 logits"
            );
        }

        std::vector<int64_t> outputShape =
            outputInfo.GetShape();

        if (outputShape.size() != 3 ||
            outputShape[0] != 1 ||
            outputShape[1] != args.sequenceLength ||
            outputShape[2] != 8)
        {
            throw std::runtime_error(
                "Unexpected PHI model output shape"
            );
        }

        const float* logits =
            outputs[0].GetTensorData<float>();

        std::vector<int> predictions;
        predictions.reserve(length);

        const int numLabels = 8;

        for (size_t token = 0; token < length; ++token)
        {
            const float* begin =
                logits + token * numLabels;

            const float* end =
                begin + numLabels;

            int predictedLabel =
                static_cast<int>(
                    std::max_element(begin, end) - begin
                );

            predictions.push_back(predictedLabel);
        }

        const auto finish =
            std::chrono::steady_clock::now();

        const double inferenceMs =
            std::chrono::duration<double, std::milli>(
                inferenceEnd - inferenceStart
            ).count();

        const double totalMs =
            std::chrono::duration<double, std::milli>(
                finish - start
            ).count();

        std::cout
            << std::fixed
            << std::setprecision(6);

        std::cout << "{";
        std::cout << "\"status\":\"success\",";
        std::cout << "\"model\":\"transformer-deid-distilbert\",";
        std::cout << "\"sequence_length\":"
                  << args.sequenceLength << ",";
        std::cout << "\"inference_ms\":"
                  << inferenceMs << ",";
        std::cout << "\"runner_total_ms\":"
                  << totalMs << ",";
        std::cout << "\"predictions\":[";

        for (size_t i = 0; i < predictions.size(); ++i)
        {
            if (i > 0)
                std::cout << ",";

            std::cout << predictions[i];
        }

        std::cout << "]}" << std::endl;

        return 0;
    }
    catch (const Ort::Exception& e)
    {
        std::cerr
            << "ONNX Runtime error: "
            << e.what() << std::endl;
    }
    catch (const std::exception& e)
    {
        std::cerr
            << "Error: "
            << e.what() << std::endl;
    }

    return 1;
}
