package awsmgn

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnNetworkMigrationDefinition`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnNetworkMigrationDefinitionProps := &CfnNetworkMigrationDefinitionProps{
//   	Name: jsii.String("name"),
//   	SourceConfigurations: &[]interface{}{
//   		&SourceConfigurationProperty{
//   			SourceEnvironment: jsii.String("sourceEnvironment"),
//   			SourceS3Configuration: &SourceS3ConfigurationProperty{
//   				S3Bucket: jsii.String("s3Bucket"),
//   				S3BucketOwner: jsii.String("s3BucketOwner"),
//   				S3Key: jsii.String("s3Key"),
//   			},
//   		},
//   	},
//   	TargetNetwork: &TargetNetworkProperty{
//   		Topology: jsii.String("topology"),
//
//   		// the properties below are optional
//   		InboundCidr: jsii.String("inboundCidr"),
//   		InspectionCidr: jsii.String("inspectionCidr"),
//   		OutboundCidr: jsii.String("outboundCidr"),
//   	},
//   	TargetS3Configuration: &TargetS3ConfigurationProperty{
//   		S3Bucket: jsii.String("s3Bucket"),
//   		S3BucketOwner: jsii.String("s3BucketOwner"),
//   	},
//
//   	// the properties below are optional
//   	CidrMappings: &[]interface{}{
//   		&CidrMappingProperty{
//   			OriginalCidr: jsii.String("originalCidr"),
//   			UpdatedCidr: jsii.String("updatedCidr"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	ScopeTags: map[string]*string{
//   		"scopeTagsKey": jsii.String("scopeTags"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetDeployment: jsii.String("targetDeployment"),
//   	VpcProvisioningStrategy: jsii.String("vpcProvisioningStrategy"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html
//
type CfnNetworkMigrationDefinitionProps struct {
	// The name of the network migration definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of source configurations for the network migration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-sourceconfigurations
	//
	SourceConfigurations interface{} `field:"required" json:"sourceConfigurations" yaml:"sourceConfigurations"`
	// Configuration for the target network topology and addressing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-targetnetwork
	//
	TargetNetwork interface{} `field:"required" json:"targetNetwork" yaml:"targetNetwork"`
	// S3 configuration for storing target network artifacts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-targets3configuration
	//
	TargetS3Configuration interface{} `field:"required" json:"targetS3Configuration" yaml:"targetS3Configuration"`
	// A list of CIDR mappings that map original source CIDR ranges to updated target CIDR ranges.
	//
	// CIDR mappings can be provided only when VpcProvisioningStrategy is USE_EXISTING.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-cidrmappings
	//
	CidrMappings interface{} `field:"optional" json:"cidrMappings" yaml:"cidrMappings"`
	// A description of the network migration definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Scope tags map for the network migration definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-scopetags
	//
	ScopeTags interface{} `field:"optional" json:"scopeTags" yaml:"scopeTags"`
	// Tags to assign to the network migration definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The target deployment configuration for the migrated network.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-targetdeployment
	//
	TargetDeployment *string `field:"optional" json:"targetDeployment" yaml:"targetDeployment"`
	// Specifies whether to create new target VPCs or use existing ones.
	//
	// CREATE_NEW provisions new target VPCs as part of the migration; USE_EXISTING migrates into existing VPCs in the target account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mgn-networkmigrationdefinition.html#cfn-mgn-networkmigrationdefinition-vpcprovisioningstrategy
	//
	VpcProvisioningStrategy *string `field:"optional" json:"vpcProvisioningStrategy" yaml:"vpcProvisioningStrategy"`
}

