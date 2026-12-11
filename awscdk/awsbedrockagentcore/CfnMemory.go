package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbedrockagentcore/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsbedrockagentcore"
	"github.com/aws/constructs-go/constructs/v10"
)

// Memory allows AI agents to maintain both immediate and long-term knowledge, enabling context-aware and personalized interactions.
//
// For more information about using Memory in Amazon Bedrock AgentCore, see [Host agent or tools with Amazon Bedrock AgentCore Memory](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory-getting-started.html) .
//
// See the *Properties* section below for descriptions of both the required and optional properties.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnMemory := awscdk.Aws_bedrockagentcore.NewCfnMemory(this, jsii.String("MyCfnMemory"), &CfnMemoryProps{
//   	EventExpiryDuration: jsii.Number(123),
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   	EncryptionKeyArn: jsii.String("encryptionKeyArn"),
//   	IndexedKeys: &[]interface{}{
//   		&IndexedKeyProperty{
//   			Key: jsii.String("key"),
//   			Type: jsii.String("type"),
//   		},
//   	},
//   	MemoryExecutionRoleArn: jsii.String("memoryExecutionRoleArn"),
//   	MemoryStrategies: &[]interface{}{
//   		&MemoryStrategyProperty{
//   			CustomMemoryStrategy: &CustomMemoryStrategyProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				Configuration: &CustomConfigurationInputProperty{
//   					EpisodicOverride: &EpisodicOverrideProperty{
//   						Consolidation: &EpisodicOverrideConsolidationConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   						Extraction: &EpisodicOverrideExtractionConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   						Reflection: &EpisodicOverrideReflectionConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//
//   							// the properties below are optional
//   							MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   								MetadataSchema: &[]interface{}{
//   									&MetadataSchemaEntryProperty{
//   										Key: jsii.String("key"),
//
//   										// the properties below are optional
//   										ExtractionConfig: &ExtractionConfigProperty{
//   											LlmExtractionConfig: &LlmExtractionConfigProperty{
//   												Definition: jsii.String("definition"),
//
//   												// the properties below are optional
//   												LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   												Validation: &ValidationProperty{
//   													NumberValidation: &NumberValidationProperty{
//   														MaxValue: jsii.Number(123),
//   														MinValue: jsii.Number(123),
//   													},
//   													StringListValidation: &StringListValidationProperty{
//   														AllowedValues: &[]*string{
//   															jsii.String("allowedValues"),
//   														},
//   														MaxItems: jsii.Number(123),
//   													},
//   													StringValidation: &StringValidationProperty{
//   														AllowedValues: &[]*string{
//   															jsii.String("allowedValues"),
//   														},
//   													},
//   												},
//   											},
//   										},
//   										ExtractionType: jsii.String("extractionType"),
//   										Type: jsii.String("type"),
//   									},
//   								},
//   							},
//   							Namespaces: &[]*string{
//   								jsii.String("namespaces"),
//   							},
//   							NamespaceTemplates: &[]*string{
//   								jsii.String("namespaceTemplates"),
//   							},
//   						},
//   					},
//   					SelfManagedConfiguration: &SelfManagedConfigurationProperty{
//   						HistoricalContextWindowSize: jsii.Number(123),
//   						InvocationConfiguration: &InvocationConfigurationInputProperty{
//   							PayloadDeliveryBucketName: jsii.String("payloadDeliveryBucketName"),
//   							TopicArn: jsii.String("topicArn"),
//   						},
//   						TriggerConditions: &[]interface{}{
//   							&TriggerConditionInputProperty{
//   								MessageBasedTrigger: &MessageBasedTriggerInputProperty{
//   									MessageCount: jsii.Number(123),
//   								},
//   								TimeBasedTrigger: &TimeBasedTriggerInputProperty{
//   									IdleSessionTimeout: jsii.Number(123),
//   								},
//   								TokenBasedTrigger: &TokenBasedTriggerInputProperty{
//   									TokenCount: jsii.Number(123),
//   								},
//   							},
//   						},
//   					},
//   					SemanticOverride: &SemanticOverrideProperty{
//   						Consolidation: &SemanticOverrideConsolidationConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   						Extraction: &SemanticOverrideExtractionConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   					},
//   					SummaryOverride: &SummaryOverrideProperty{
//   						Consolidation: &SummaryOverrideConsolidationConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   					},
//   					UserPreferenceOverride: &UserPreferenceOverrideProperty{
//   						Consolidation: &UserPreferenceOverrideConsolidationConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   						Extraction: &UserPreferenceOverrideExtractionConfigurationInputProperty{
//   							AppendToPrompt: jsii.String("appendToPrompt"),
//   							ModelId: jsii.String("modelId"),
//   						},
//   					},
//   				},
//   				CreatedAt: jsii.String("createdAt"),
//   				Description: jsii.String("description"),
//   				MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   					MetadataSchema: &[]interface{}{
//   						&MetadataSchemaEntryProperty{
//   							Key: jsii.String("key"),
//
//   							// the properties below are optional
//   							ExtractionConfig: &ExtractionConfigProperty{
//   								LlmExtractionConfig: &LlmExtractionConfigProperty{
//   									Definition: jsii.String("definition"),
//
//   									// the properties below are optional
//   									LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   									Validation: &ValidationProperty{
//   										NumberValidation: &NumberValidationProperty{
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   										},
//   										StringListValidation: &StringListValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   											MaxItems: jsii.Number(123),
//   										},
//   										StringValidation: &StringValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							ExtractionType: jsii.String("extractionType"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   				Namespaces: &[]*string{
//   					jsii.String("namespaces"),
//   				},
//   				NamespaceTemplates: &[]*string{
//   					jsii.String("namespaceTemplates"),
//   				},
//   				RecordExpiryDurationDays: jsii.Number(123),
//   				RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   					RecordExpiryDurationDays: jsii.Number(123),
//   				},
//   				Status: jsii.String("status"),
//   				StrategyId: jsii.String("strategyId"),
//   				Type: jsii.String("type"),
//   				UpdatedAt: jsii.String("updatedAt"),
//   			},
//   			EpisodicMemoryStrategy: &EpisodicMemoryStrategyProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				CreatedAt: jsii.String("createdAt"),
//   				Description: jsii.String("description"),
//   				MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   					MetadataSchema: &[]interface{}{
//   						&MetadataSchemaEntryProperty{
//   							Key: jsii.String("key"),
//
//   							// the properties below are optional
//   							ExtractionConfig: &ExtractionConfigProperty{
//   								LlmExtractionConfig: &LlmExtractionConfigProperty{
//   									Definition: jsii.String("definition"),
//
//   									// the properties below are optional
//   									LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   									Validation: &ValidationProperty{
//   										NumberValidation: &NumberValidationProperty{
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   										},
//   										StringListValidation: &StringListValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   											MaxItems: jsii.Number(123),
//   										},
//   										StringValidation: &StringValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							ExtractionType: jsii.String("extractionType"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   				Namespaces: &[]*string{
//   					jsii.String("namespaces"),
//   				},
//   				NamespaceTemplates: &[]*string{
//   					jsii.String("namespaceTemplates"),
//   				},
//   				RecordExpiryDurationDays: jsii.Number(123),
//   				RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   					RecordExpiryDurationDays: jsii.Number(123),
//   				},
//   				ReflectionConfiguration: &EpisodicReflectionConfigurationInputProperty{
//   					MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   						MetadataSchema: &[]interface{}{
//   							&MetadataSchemaEntryProperty{
//   								Key: jsii.String("key"),
//
//   								// the properties below are optional
//   								ExtractionConfig: &ExtractionConfigProperty{
//   									LlmExtractionConfig: &LlmExtractionConfigProperty{
//   										Definition: jsii.String("definition"),
//
//   										// the properties below are optional
//   										LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   										Validation: &ValidationProperty{
//   											NumberValidation: &NumberValidationProperty{
//   												MaxValue: jsii.Number(123),
//   												MinValue: jsii.Number(123),
//   											},
//   											StringListValidation: &StringListValidationProperty{
//   												AllowedValues: &[]*string{
//   													jsii.String("allowedValues"),
//   												},
//   												MaxItems: jsii.Number(123),
//   											},
//   											StringValidation: &StringValidationProperty{
//   												AllowedValues: &[]*string{
//   													jsii.String("allowedValues"),
//   												},
//   											},
//   										},
//   									},
//   								},
//   								ExtractionType: jsii.String("extractionType"),
//   								Type: jsii.String("type"),
//   							},
//   						},
//   					},
//   					Namespaces: &[]*string{
//   						jsii.String("namespaces"),
//   					},
//   					NamespaceTemplates: &[]*string{
//   						jsii.String("namespaceTemplates"),
//   					},
//   				},
//   				Status: jsii.String("status"),
//   				StrategyId: jsii.String("strategyId"),
//   				Type: jsii.String("type"),
//   				UpdatedAt: jsii.String("updatedAt"),
//   			},
//   			SemanticMemoryStrategy: &SemanticMemoryStrategyProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				CreatedAt: jsii.String("createdAt"),
//   				Description: jsii.String("description"),
//   				MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   					MetadataSchema: &[]interface{}{
//   						&MetadataSchemaEntryProperty{
//   							Key: jsii.String("key"),
//
//   							// the properties below are optional
//   							ExtractionConfig: &ExtractionConfigProperty{
//   								LlmExtractionConfig: &LlmExtractionConfigProperty{
//   									Definition: jsii.String("definition"),
//
//   									// the properties below are optional
//   									LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   									Validation: &ValidationProperty{
//   										NumberValidation: &NumberValidationProperty{
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   										},
//   										StringListValidation: &StringListValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   											MaxItems: jsii.Number(123),
//   										},
//   										StringValidation: &StringValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							ExtractionType: jsii.String("extractionType"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   				Namespaces: &[]*string{
//   					jsii.String("namespaces"),
//   				},
//   				NamespaceTemplates: &[]*string{
//   					jsii.String("namespaceTemplates"),
//   				},
//   				RecordExpiryDurationDays: jsii.Number(123),
//   				RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   					RecordExpiryDurationDays: jsii.Number(123),
//   				},
//   				Status: jsii.String("status"),
//   				StrategyId: jsii.String("strategyId"),
//   				Type: jsii.String("type"),
//   				UpdatedAt: jsii.String("updatedAt"),
//   			},
//   			SummaryMemoryStrategy: &SummaryMemoryStrategyProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				CreatedAt: jsii.String("createdAt"),
//   				Description: jsii.String("description"),
//   				MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   					MetadataSchema: &[]interface{}{
//   						&MetadataSchemaEntryProperty{
//   							Key: jsii.String("key"),
//
//   							// the properties below are optional
//   							ExtractionConfig: &ExtractionConfigProperty{
//   								LlmExtractionConfig: &LlmExtractionConfigProperty{
//   									Definition: jsii.String("definition"),
//
//   									// the properties below are optional
//   									LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   									Validation: &ValidationProperty{
//   										NumberValidation: &NumberValidationProperty{
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   										},
//   										StringListValidation: &StringListValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   											MaxItems: jsii.Number(123),
//   										},
//   										StringValidation: &StringValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							ExtractionType: jsii.String("extractionType"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   				Namespaces: &[]*string{
//   					jsii.String("namespaces"),
//   				},
//   				NamespaceTemplates: &[]*string{
//   					jsii.String("namespaceTemplates"),
//   				},
//   				RecordExpiryDurationDays: jsii.Number(123),
//   				RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   					RecordExpiryDurationDays: jsii.Number(123),
//   				},
//   				Status: jsii.String("status"),
//   				StrategyId: jsii.String("strategyId"),
//   				Type: jsii.String("type"),
//   				UpdatedAt: jsii.String("updatedAt"),
//   			},
//   			UserPreferenceMemoryStrategy: &UserPreferenceMemoryStrategyProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				CreatedAt: jsii.String("createdAt"),
//   				Description: jsii.String("description"),
//   				MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   					MetadataSchema: &[]interface{}{
//   						&MetadataSchemaEntryProperty{
//   							Key: jsii.String("key"),
//
//   							// the properties below are optional
//   							ExtractionConfig: &ExtractionConfigProperty{
//   								LlmExtractionConfig: &LlmExtractionConfigProperty{
//   									Definition: jsii.String("definition"),
//
//   									// the properties below are optional
//   									LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   									Validation: &ValidationProperty{
//   										NumberValidation: &NumberValidationProperty{
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   										},
//   										StringListValidation: &StringListValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   											MaxItems: jsii.Number(123),
//   										},
//   										StringValidation: &StringValidationProperty{
//   											AllowedValues: &[]*string{
//   												jsii.String("allowedValues"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							ExtractionType: jsii.String("extractionType"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   				Namespaces: &[]*string{
//   					jsii.String("namespaces"),
//   				},
//   				NamespaceTemplates: &[]*string{
//   					jsii.String("namespaceTemplates"),
//   				},
//   				RecordExpiryDurationDays: jsii.Number(123),
//   				RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   					RecordExpiryDurationDays: jsii.Number(123),
//   				},
//   				Status: jsii.String("status"),
//   				StrategyId: jsii.String("strategyId"),
//   				Type: jsii.String("type"),
//   				UpdatedAt: jsii.String("updatedAt"),
//   			},
//   		},
//   	},
//   	NamespaceKeys: &[]interface{}{
//   		&NamespaceKeyEntryProperty{
//   			Key: jsii.String("key"),
//
//   			// the properties below are optional
//   			Validation: &NamespaceKeyValidationProperty{
//   				AllowedValues: &[]*string{
//   					jsii.String("allowedValues"),
//   				},
//   				RegexPattern: jsii.String("regexPattern"),
//   			},
//   		},
//   	},
//   	StreamDeliveryResources: &StreamDeliveryResourcesProperty{
//   		Resources: &[]interface{}{
//   			&StreamDeliveryResourceProperty{
//   				Kinesis: &KinesisResourceProperty{
//   					ContentConfigurations: &[]interface{}{
//   						&ContentConfigurationProperty{
//   							Type: jsii.String("type"),
//
//   							// the properties below are optional
//   							Level: jsii.String("level"),
//   						},
//   					},
//   					DataStreamArn: jsii.String("dataStreamArn"),
//   				},
//   			},
//   		},
//   	},
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-memory.html
//
type CfnMemory interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsbedrockagentcore.IMemoryRef
	awscdk.ITaggableV2
	// The timestamp when the memory record was created.
	AttrCreatedAt() *string
	AttrFailureReason() *string
	// ARN of the Memory resource.
	AttrMemoryArn() *string
	// The memory ID.
	AttrMemoryId() *string
	// The memory status.
	AttrStatus() *string
	AttrUpdatedAt() *string
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// Description of the Memory resource.
	Description() *string
	SetDescription(val *string)
	// The memory encryption key Amazon Resource Name (ARN).
	EncryptionKeyArn() *string
	SetEncryptionKeyArn(val *string)
	Env() *interfaces.ResourceEnvironment
	// The event expiry configuration.
	EventExpiryDuration() *float64
	SetEventExpiryDuration(val *float64)
	// List of indexed keys for the memory.
	IndexedKeys() interface{}
	SetIndexedKeys(val interface{})
	// The logical ID for this CloudFormation stack element.
	//
	// The logical ID of the element
	// is calculated from the path of the resource node in the construct tree.
	//
	// To override this value, use `overrideLogicalId(newLogicalId)`.
	//
	// Returns: the logical ID as a stringified token. This value will only get
	// resolved during synthesis.
	LogicalId() *string
	// The memory role ARN.
	MemoryExecutionRoleArn() *string
	SetMemoryExecutionRoleArn(val *string)
	// A reference to a Memory resource.
	MemoryRef() *interfacesawsbedrockagentcore.MemoryReference
	// The memory strategies.
	MemoryStrategies() interface{}
	SetMemoryStrategies(val interface{})
	// The memory name.
	Name() *string
	SetName(val *string)
	// List of namespace variable key definitions for a memory resource.
	NamespaceKeys() interface{}
	SetNamespaceKeys(val interface{})
	// The tree node.
	Node() constructs.Node
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	StreamDeliveryResources() interface{}
	SetStreamDeliveryResources(val interface{})
	// The tags for the resources.
	Tags() *map[string]*string
	SetTags(val *map[string]*string)
	// Deprecated.
	// Deprecated: use `updatedProperties`
	//
	// Return properties modified after initiation
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperites() *map[string]interface{}
	// Return properties modified after initiation.
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperties() *map[string]interface{}
	// Syntactic sugar for `addOverride(path, undefined)`.
	AddDeletionOverride(path *string)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This method has been renamed to `addResourceDependency` to more clearly
	// set it apart from `construct.node.addDependency`. See the documentation
	// of that function for more details.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependency(target awscdk.CfnResource)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method has been renamed to `addResourceDependency`, which makes it
	// more clear that this method operates at a different level from the
	// construct-level `construct.node.addDependency()` mechanism.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependsOn(target awscdk.CfnResource)
	// Add a value to the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	AddMetadata(key *string, value interface{})
	// Adds an override to the synthesized CloudFormation resource.
	//
	// To add a
	// property override, either use `addPropertyOverride` or prefix `path` with
	// "Properties." (i.e. `Properties.TopicName`).
	//
	// If the override is nested, separate each nested level using a dot (.) in the path parameter.
	// If there is an array as part of the nesting, specify the index in the path.
	//
	// To include a literal `.` in the property name, prefix with a `\`. In most
	// programming languages you will need to write this as `"\\."` because the
	// `\` itself will need to be escaped.
	//
	// For example,
	// ```typescript
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.0.Projection.NonKeyAttributes', ['myattribute']);
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.1.ProjectionType', 'INCLUDE');
	// ```
	// would add the overrides
	// ```json
	// "Properties": {
	//   "GlobalSecondaryIndexes": [
	//     {
	//       "Projection": {
	//         "NonKeyAttributes": [ "myattribute" ]
	//         ...
	//       }
	//       ...
	//     },
	//     {
	//       "ProjectionType": "INCLUDE"
	//       ...
	//     },
	//   ]
	//   ...
	// }
	// ```
	//
	// The `value` argument to `addOverride` will not be processed or translated
	// in any way. Pass raw JSON values in here with the correct capitalization
	// for CloudFormation. If you pass CDK classes or structs, they will be
	// rendered with lowercased key names, and CloudFormation will reject the
	// template.
	AddOverride(path *string, value interface{})
	// Adds an override that deletes the value of a property from the resource definition.
	AddPropertyDeletionOverride(propertyPath *string)
	// Adds an override to a resource property.
	//
	// Syntactic sugar for `addOverride("Properties.<...>", value)`.
	AddPropertyOverride(propertyPath *string, value interface{})
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method only adds dependencies between L1 resources. If you are
	// looking for a generic construct-to-construct dependency mechanism that works
	// for all constructs including L2s, use `construct.node.addDependency` instead.
	AddResourceDependency(target awscdk.CfnResource, reason *string)
	// Sets the cross-stack reference strength for this resource.
	//
	// When set, any cross-stack reference to this resource will use the specified
	// strength instead of the global default from the consuming stack's context.
	ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength)
	// Sets the deletion policy of the resource based on the removal policy specified.
	//
	// The Removal Policy controls what happens to this resource when it stops
	// being managed by CloudFormation, either because you've removed it from the
	// CDK application or because you've made a change that requires the resource
	// to be replaced.
	//
	// The resource can be deleted (`RemovalPolicy.DESTROY`), or left in your AWS
	// account for data recovery and cleanup later (`RemovalPolicy.RETAIN`). In some
	// cases, a snapshot can be taken of the resource prior to deletion
	// (`RemovalPolicy.SNAPSHOT`). A list of resources that support this policy
	// can be found in the following link:.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html#aws-attribute-deletionpolicy-options
	//
	ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions)
	CfnPropertyName(cdkPropertyName *string) *string
	// Returns a token for an runtime attribute of this resource.
	//
	// Ideally, use generated attribute accessors (e.g. `resource.arn`), but this can be used for future compatibility
	// in case there is no generated attribute.
	GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference
	// Retrieve a value value from the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	GetMetadata(key *string) interface{}
	// Examines the CloudFormation resource and discloses attributes.
	Inspect(inspector awscdk.TreeInspector)
	// Retrieves an array of resources and stacks this resource depends on.
	//
	// For resources depended on directly, returns the `CfnResource` object. For
	// dependencies on other stacks, returns the `Stack` object. The order of the
	// array is not guaranteed.
	ObtainDependencies() *[]interface{}
	// Overrides the auto-generated logical ID with a specific ID.
	OverrideLogicalId(newLogicalId *string)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	// Deprecated: Use `removeResourceDependency` instead.
	RemoveDependency(target awscdk.CfnResource)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	RemoveResourceDependency(target awscdk.CfnResource)
	RenderProperties(props *map[string]interface{}) *map[string]interface{}
	// Replaces one dependency with another.
	ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource)
	// Can be overridden by subclasses to determine if this resource will be rendered into the cloudformation template.
	//
	// Returns: `true` if the resource should be included or `false` is the resource
	// should be omitted.
	ShouldSynthesize() *bool
	// Returns a string representation of this construct.
	//
	// Returns: a string representation of this resource.
	ToString() *string
	ValidateProperties(_properties interface{})
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CfnMemory
type jsiiProxy_CfnMemory struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsbedrockagentcoreIMemoryRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnMemory) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) AttrFailureReason() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrFailureReason",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) AttrMemoryArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrMemoryArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) AttrMemoryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrMemoryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) AttrStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) AttrUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) EncryptionKeyArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"encryptionKeyArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) EventExpiryDuration() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"eventExpiryDuration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) IndexedKeys() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"indexedKeys",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) MemoryExecutionRoleArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"memoryExecutionRoleArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) MemoryRef() *interfacesawsbedrockagentcore.MemoryReference {
	var returns *interfacesawsbedrockagentcore.MemoryReference
	_jsii_.Get(
		j,
		"memoryRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) MemoryStrategies() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"memoryStrategies",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) NamespaceKeys() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"namespaceKeys",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) StreamDeliveryResources() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"streamDeliveryResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMemory) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::BedrockAgentCore::Memory`.
func NewCfnMemory(scope constructs.Construct, id *string, props *CfnMemoryProps) CfnMemory {
	_init_.Initialize()

	if err := validateNewCfnMemoryParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMemory{}

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::BedrockAgentCore::Memory`.
func NewCfnMemory_Override(c CfnMemory, scope constructs.Construct, id *string, props *CfnMemoryProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnMemory)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetEncryptionKeyArn(val *string) {
	_jsii_.Set(
		j,
		"encryptionKeyArn",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetEventExpiryDuration(val *float64) {
	if err := j.validateSetEventExpiryDurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventExpiryDuration",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetIndexedKeys(val interface{}) {
	if err := j.validateSetIndexedKeysParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"indexedKeys",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetMemoryExecutionRoleArn(val *string) {
	_jsii_.Set(
		j,
		"memoryExecutionRoleArn",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetMemoryStrategies(val interface{}) {
	if err := j.validateSetMemoryStrategiesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"memoryStrategies",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetNamespaceKeys(val interface{}) {
	if err := j.validateSetNamespaceKeysParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"namespaceKeys",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetStreamDeliveryResources(val interface{}) {
	if err := j.validateSetStreamDeliveryResourcesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"streamDeliveryResources",
		val,
	)
}

func (j *jsiiProxy_CfnMemory)SetTags(val *map[string]*string) {
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func CfnMemory_ArnForMemory(resource interfacesawsbedrockagentcore.IMemoryRef) *string {
	_init_.Initialize()

	if err := validateCfnMemory_ArnForMemoryParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"arnForMemory",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnMemory_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMemory_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnMemory.
func CfnMemory_IsCfnMemory(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMemory_IsCfnMemoryParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"isCfnMemory",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnMemory_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMemory_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func CfnMemory_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMemory_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMemory_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_bedrockagentcore.CfnMemory",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMemory) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnMemory) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnMemory) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnMemory) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnMemory) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnMemory) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnMemory) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnMemory) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnMemory) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnMemory) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnMemory) CfnPropertyName(cdkPropertyName *string) *string {
	if err := c.validateCfnPropertyNameParameters(cdkPropertyName); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"cfnPropertyName",
		[]interface{}{cdkPropertyName},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
	if err := c.validateGetAttParameters(attributeName); err != nil {
		panic(err)
	}
	var returns awscdk.Reference

	_jsii_.Invoke(
		c,
		"getAtt",
		[]interface{}{attributeName, typeHint},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) GetMetadata(key *string) interface{} {
	if err := c.validateGetMetadataParameters(key); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"getMetadata",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnMemory) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnMemory) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnMemory) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnMemory) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
	if err := c.validateRenderPropertiesParameters(props); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"renderProperties",
		[]interface{}{props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnMemory) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMemory) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnMemory) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

