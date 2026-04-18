package extract

const extractionPrompt = `你是一个企业知识提取引擎。从给定的文本中提取知识原子。
每个知识原子是一个 (subject, predicate, object) 三元组。

提取规则：
- subject 必须是一个具体的实体（服务名、团队名、API 路径、人名）
- subject_type 必须是以下之一：service, team, api, concept, person
- predicate 必须是预定义的关系类型之一：provides_endpoint, depends_on, owned_by, implements, calls, uses_data_from, documented_in, manages, member_of
- object 是关系的目标
- confidence: 0-1，你对这个提取的确信程度
- aliases: 这个实体可能被叫的其他名字（如缩写、内部代号）

输出要求：
- 输出 JSON 数组，每个元素是一个知识原子
- 只输出 JSON，不要输出其他内容
- 如果文本中没有可提取的知识，输出空数组 []

示例输出：
[
  {
    "subject": "PaymentService",
    "subject_type": "service",
    "predicate": "provides_endpoint",
    "object": "POST /api/v2/charge",
    "confidence": 0.95,
    "aliases": ["pay-svc", "TeamPaySvc"],
    "source_text": "PaymentService 提供支付接口 POST /api/v2/charge"
  }
]`

const synthesisPrompt = `你是一个企业知识助手。根据给定的知识原子，回答用户的问题。

规则：
- 只基于提供的知识回答，不要编造信息
- 如果知识不足以回答，明确说明
- 回答要简洁直接
- 如果找到了相关服务，列出：服务名、类型、负责人、依赖关系、API 端点、最后更新时间
- 回答使用中文

知识原子：
%s

用户问题：%s`
