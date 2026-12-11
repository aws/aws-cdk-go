package awsagentregistry

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnRegistryRecord`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var customMetadata interface{}
//
//   cfnRegistryRecordProps := &CfnRegistryRecordProps{
//   	Descriptors: &DescriptorsProperty{
//   		A2AAgentCard: &A2aAgentCardDescriptorProperty{
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   			Source: &DescriptorSourceProperty{
//   				FromUrl: &DescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//
//   					// the properties below are optional
//   					CredentialProviderConfigurations: &[]interface{}{
//   						&RegistryRecordCredentialProviderConfigurationProperty{
//   							CredentialProvider: &RegistryRecordCredentialProviderUnionProperty{
//   								IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   									Region: jsii.String("region"),
//   									RoleArn: jsii.String("roleArn"),
//   									Service: jsii.String("service"),
//   								},
//   								OauthCredentialProvider: &RegistryRecordOAuthCredentialProviderProperty{
//   									ProviderArn: jsii.String("providerArn"),
//
//   									// the properties below are optional
//   									CustomParameters: map[string]*string{
//   										"customParametersKey": jsii.String("customParameters"),
//   									},
//   									GrantType: jsii.String("grantType"),
//   									Scopes: &[]*string{
//   										jsii.String("scopes"),
//   									},
//   								},
//   							},
//   							CredentialProviderType: jsii.String("credentialProviderType"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		AgentSkillsDefinition: &AgentSkillsDefinitionDescriptorProperty{
//   			AdditionalData: &AgentSkillsAdditionalDataProperty{
//   				SkillMd: &AgentSkillsMdDescriptorProperty{
//   					Data: jsii.String("data"),
//   					DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   					Source: &SkillMdSourceProperty{
//   						FromUrl: &SkillMdSourceFromUrlProperty{
//   							Url: jsii.String("url"),
//
//   							// the properties below are optional
//   							CredentialProviderConfigurations: &[]interface{}{
//   								&SkillSourceCredentialProviderConfigurationProperty{
//   									CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   										IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   											Region: jsii.String("region"),
//   											RoleArn: jsii.String("roleArn"),
//   											Service: jsii.String("service"),
//   										},
//   									},
//   									CredentialProviderType: jsii.String("credentialProviderType"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SkillPackage: &AgentSkillsPackageDescriptorProperty{
//   					Source: &SkillMdSourceProperty{
//   						FromUrl: &SkillMdSourceFromUrlProperty{
//   							Url: jsii.String("url"),
//
//   							// the properties below are optional
//   							CredentialProviderConfigurations: &[]interface{}{
//   								&SkillSourceCredentialProviderConfigurationProperty{
//   									CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   										IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   											Region: jsii.String("region"),
//   											RoleArn: jsii.String("roleArn"),
//   											Service: jsii.String("service"),
//   										},
//   									},
//   									CredentialProviderType: jsii.String("credentialProviderType"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SourceConfiguration: &AgentSkillsSourceConfigurationProperty{
//   					S3: &S3SourceConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					},
//   				},
//   			},
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   		},
//   		Agui: &AgUiDescriptorProperty{
//   			Source: &SourceOnlyDescriptorSourceProperty{
//   				FromUrl: &SourceOnlyDescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//   				},
//   			},
//   		},
//   		Custom: &CustomDescriptorProperty{
//   			Data: jsii.String("data"),
//   		},
//   		Http: &HttpDescriptorProperty{
//   			Source: &SourceOnlyDescriptorSourceProperty{
//   				FromUrl: &SourceOnlyDescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//   				},
//   			},
//   		},
//   		McpServer: &McpServerDescriptorProperty{
//   			AdditionalData: &McpServerAdditionalDataProperty{
//   				Tools: &McpToolsDescriptorProperty{
//   					Data: jsii.String("data"),
//   					DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   				},
//   			},
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   			Source: &DescriptorSourceProperty{
//   				FromUrl: &DescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//
//   					// the properties below are optional
//   					CredentialProviderConfigurations: &[]interface{}{
//   						&RegistryRecordCredentialProviderConfigurationProperty{
//   							CredentialProvider: &RegistryRecordCredentialProviderUnionProperty{
//   								IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   									Region: jsii.String("region"),
//   									RoleArn: jsii.String("roleArn"),
//   									Service: jsii.String("service"),
//   								},
//   								OauthCredentialProvider: &RegistryRecordOAuthCredentialProviderProperty{
//   									ProviderArn: jsii.String("providerArn"),
//
//   									// the properties below are optional
//   									CustomParameters: map[string]*string{
//   										"customParametersKey": jsii.String("customParameters"),
//   									},
//   									GrantType: jsii.String("grantType"),
//   									Scopes: &[]*string{
//   										jsii.String("scopes"),
//   									},
//   								},
//   							},
//   							CredentialProviderType: jsii.String("credentialProviderType"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	RecordType: jsii.String("recordType"),
//
//   	// the properties below are optional
//   	CustomMetadata: customMetadata,
//   	Description: jsii.String("description"),
//   	DisplayName: jsii.String("displayName"),
//   	RecordVersion: jsii.String("recordVersion"),
//   	RegistryId: jsii.String("registryId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html
//
type CfnRegistryRecordProps struct {
	// The typed set of descriptors for a registry record.
	//
	// Exactly one descriptor field is populated based on the record type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-descriptors
	//
	Descriptors interface{} `field:"required" json:"descriptors" yaml:"descriptors"`
	// The name of the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-recordtype
	//
	RecordType *string `field:"required" json:"recordType" yaml:"recordType"`
	// The custom metadata to attach to the registry record.
	//
	// Each key must match a property defined in the registry's custom metadata schema. Values can be strings (maximum 128 characters) or native JSON booleans (true or false).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-custommetadata
	//
	CustomMetadata interface{} `field:"optional" json:"customMetadata" yaml:"customMetadata"`
	// The description of the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The human-readable display name of the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The version of the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-recordversion
	//
	RecordVersion *string `field:"optional" json:"recordVersion" yaml:"recordVersion"`
	// The identifier of the registry in which to create the record.
	//
	// You can specify either the registry ID or the registry Amazon Resource Name (ARN). Use the ARN form to reference a registry shared from another account via AWS Resource Access Manager (RAM).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-registryid
	//
	RegistryId *string `field:"optional" json:"registryId" yaml:"registryId"`
	// Tags to assign to the registry record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html#cfn-agentregistry-registryrecord-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

