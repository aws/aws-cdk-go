package awsiotanalytics

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiotanalytics/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// AWS::IoTAnalytics::Datastore resource is a repository for messages.
//
// For more information, see [How to Use](https://docs.aws.amazon.com/iotanalytics/latest/userguide/welcome.html#aws-iot-analytics-how) in the *User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var jsonConfiguration interface{}
//   var mergeStrategy IMergeStrategy
//   var serviceManagedS3 interface{}
//
//   cfnDatastorePropsMixin := awscdkcfnpropertymixins.Aws_iotanalytics.NewCfnDatastorePropsMixin(&CfnDatastoreMixinProps{
//   	DatastoreName: jsii.String("datastoreName"),
//   	DatastorePartitions: &DatastorePartitionsProperty{
//   		Partitions: &[]interface{}{
//   			&DatastorePartitionProperty{
//   				Partition: &PartitionProperty{
//   					AttributeName: jsii.String("attributeName"),
//   				},
//   				TimestampPartition: &TimestampPartitionProperty{
//   					AttributeName: jsii.String("attributeName"),
//   					TimestampFormat: jsii.String("timestampFormat"),
//   				},
//   			},
//   		},
//   	},
//   	DatastoreStorage: &DatastoreStorageProperty{
//   		CustomerManagedS3: &CustomerManagedS3Property{
//   			Bucket: jsii.String("bucket"),
//   			KeyPrefix: jsii.String("keyPrefix"),
//   			RoleArn: jsii.String("roleArn"),
//   		},
//   		IotSiteWiseMultiLayerStorage: &IotSiteWiseMultiLayerStorageProperty{
//   			CustomerManagedS3Storage: &CustomerManagedS3StorageProperty{
//   				Bucket: jsii.String("bucket"),
//   				KeyPrefix: jsii.String("keyPrefix"),
//   			},
//   		},
//   		ServiceManagedS3: serviceManagedS3,
//   	},
//   	FileFormatConfiguration: &FileFormatConfigurationProperty{
//   		JsonConfiguration: jsonConfiguration,
//   		ParquetConfiguration: &ParquetConfigurationProperty{
//   			SchemaDefinition: &SchemaDefinitionProperty{
//   				Columns: &[]interface{}{
//   					&ColumnProperty{
//   						Name: jsii.String("name"),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	RetentionPeriod: &RetentionPeriodProperty{
//   		NumberOfDays: jsii.Number(123),
//   		Unlimited: jsii.Boolean(false),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iotanalytics-datastore.html
//
type CfnDatastorePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDatastoreMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDatastorePropsMixin
type jsiiProxy_CfnDatastorePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDatastorePropsMixin) Props() *CfnDatastoreMixinProps {
	var returns *CfnDatastoreMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDatastorePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IoTAnalytics::Datastore`.
func NewCfnDatastorePropsMixin(props *CfnDatastoreMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDatastorePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDatastorePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDatastorePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotanalytics.CfnDatastorePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IoTAnalytics::Datastore`.
func NewCfnDatastorePropsMixin_Override(c CfnDatastorePropsMixin, props *CfnDatastoreMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotanalytics.CfnDatastorePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDatastorePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDatastorePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iotanalytics.CfnDatastorePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDatastorePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iotanalytics.CfnDatastorePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDatastorePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDatastorePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

