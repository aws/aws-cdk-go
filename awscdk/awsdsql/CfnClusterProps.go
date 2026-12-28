package awsdsql

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnCluster`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnClusterProps := &CfnClusterProps{
//   	DeletionProtectionEnabled: jsii.Boolean(false),
//   	KmsEncryptionKey: jsii.String("kmsEncryptionKey"),
//   	MetricGroups: &[]interface{}{
//   		&MetricGroupProperty{
//   			MetricGroup: jsii.String("metricGroup"),
//   		},
//   	},
//   	MultiRegionProperties: &MultiRegionPropertiesProperty{
//   		Clusters: &[]*string{
//   			jsii.String("clusters"),
//   		},
//   		WitnessRegion: jsii.String("witnessRegion"),
//   	},
//   	PolicyDocument: jsii.String("policyDocument"),
//   	RecoveryPeriodInDays: jsii.Number(123),
//   	Source: &SourceProperty{
//   		PointInTime: &PointInTimeSourceProperty{
//   			SourceClusterIdentifier: jsii.String("sourceClusterIdentifier"),
//   			Target: &PointInTimeTargetProperty{
//   				Timespec: &TimespecProperty{
//   					Seconds: jsii.Number(123),
//
//   					// the properties below are optional
//   					Nanoseconds: jsii.Number(123),
//   				},
//   				Timestamp: jsii.String("timestamp"),
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html
//
type CfnClusterProps struct {
	// Whether deletion protection is enabled on this cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-deletionprotectionenabled
	//
	DeletionProtectionEnabled interface{} `field:"optional" json:"deletionProtectionEnabled" yaml:"deletionProtectionEnabled"`
	// The KMS key that encrypts data on the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-kmsencryptionkey
	//
	KmsEncryptionKey *string `field:"optional" json:"kmsEncryptionKey" yaml:"kmsEncryptionKey"`
	// The Advanced monitoring metric groups to enable on the cluster.
	//
	// Omit to enable none.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-metricgroups
	//
	MetricGroups interface{} `field:"optional" json:"metricGroups" yaml:"metricGroups"`
	// Defines the structure for multi-Region cluster configurations, containing the witness Region and peered cluster settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-multiregionproperties
	//
	MultiRegionProperties interface{} `field:"optional" json:"multiRegionProperties" yaml:"multiRegionProperties"`
	// A resource-based policy document in JSON format.
	//
	// Length constraints: Minimum length of 1. Maximum length of 20480 characters (approximately 20KB).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-policydocument
	//
	PolicyDocument *string `field:"optional" json:"policyDocument" yaml:"policyDocument"`
	// The number of days the cluster can be recovered back to, from 0 to 35.
	//
	// 0 turns point-in-time recovery off. If omitted on create, the service default applies; a cluster created from Source gets 0. Removing the property sets it to 0, which turns point-in-time recovery off.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-recoveryperiodindays
	//
	RecoveryPeriodInDays *float64 `field:"optional" json:"recoveryPeriodInDays" yaml:"recoveryPeriodInDays"`
	// Creates this cluster from another cluster's data.
	//
	// Keep this property in the template for the life of the cluster: changing or removing it replaces the cluster with a new one, and CloudFormation deletes this cluster unless UpdateReplacePolicy is Retain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// A map of key and value pairs this cluster is tagged with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-cluster.html#cfn-dsql-cluster-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

