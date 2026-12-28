package awss3express

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3express/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::S3Express::DirectoryBucket` resource defines an Amazon S3 directory bucket in the same AWS Region where you create the AWS CloudFormation stack.
//
// To control how AWS CloudFormation handles the bucket when the stack is deleted, you can set a deletion policy for your bucket. You can choose to *retain* the bucket or to *delete* the bucket. For more information, see [DeletionPolicy attribute](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html) .
//
// > You can only delete empty buckets. Deletion fails for buckets that have contents.
//
// - **Permissions** - The required permissions for CloudFormation to use are based on the operations that are performed on the stack.
//
// - Create
//
// - s3express:CreateBucket
// - s3express:ListAllMyDirectoryBuckets
// - Read
//
// - s3express:ListAllMyDirectoryBuckets
// - ec2:DescribeAvailabilityZones
// - Delete
//
// - s3express:DeleteBucket
// - s3express:ListAllMyDirectoryBuckets
// - List
//
// - s3express:ListAllMyDirectoryBuckets
// - PutBucketEncryption
//
// - s3express:PutEncryptionConfiguration
// - To set a directory bucket default encryption with SSE-KMS, you must also have the kms:GenerateDataKey and kms:Decrypt permissions in IAM identity-based policies and AWS KMS key policies for the target AWS KMS key.
// - GetBucketEncryption
//
// - s3express:GetBucketEncryption
// - DeleteBucketEncryption
//
// - s3express:PutEncryptionConfiguration
//
// The following operations are related to `AWS::S3Express::DirectoryBucket` :
//
// - [CreateBucket](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CreateBucket.html)
// - [ListDirectoryBuckets](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListDirectoryBuckets.html)
// - [DeleteBucket](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteBucket.html)
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3express as s3express } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnDirectoryBucketPropsMixin = new s3express.CfnDirectoryBucketPropsMixin({
//     bucketEncryption: {
//       serverSideEncryptionConfiguration: [{
//         bucketKeyEnabled: false,
//         serverSideEncryptionByDefault: {
//           kmsMasterKeyId: 'kmsMasterKeyId',
//           sseAlgorithm: 'sseAlgorithm',
//         },
//       }],
//     },
//     bucketName: 'bucketName',
//     dataRedundancy: 'dataRedundancy',
//     inventoryConfigurations: [{
//       destination: {
//         bucketAccountId: 'bucketAccountId',
//         bucketArn: 'bucketArn',
//         format: 'format',
//         prefix: 'prefix',
//       },
//       enabled: false,
//       id: 'id',
//       includedObjectVersions: 'includedObjectVersions',
//       optionalFields: ['optionalFields'],
//       prefix: 'prefix',
//       scheduleFrequency: 'scheduleFrequency',
//     }],
//     lifecycleConfiguration: {
//       rules: [{
//         abortIncompleteMultipartUpload: {
//           daysAfterInitiation: 123,
//         },
//         expirationInDays: 123,
//         id: 'id',
//         objectSizeGreaterThan: 'objectSizeGreaterThan',
//         objectSizeLessThan: 'objectSizeLessThan',
//         prefix: 'prefix',
//         status: 'status',
//       }],
//     },
//     locationName: 'locationName',
//     metricsConfigurations: [{
//       accessPointArn: 'accessPointArn',
//       id: 'id',
//       prefix: 'prefix',
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3express-directorybucket.html
//
type CfnDirectoryBucketPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDirectoryBucketMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDirectoryBucketPropsMixin
type jsiiProxy_CfnDirectoryBucketPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDirectoryBucketPropsMixin) Props() *CfnDirectoryBucketMixinProps {
	var returns *CfnDirectoryBucketMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDirectoryBucketPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::S3Express::DirectoryBucket`.
func NewCfnDirectoryBucketPropsMixin(props *CfnDirectoryBucketMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDirectoryBucketPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDirectoryBucketPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDirectoryBucketPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3express.CfnDirectoryBucketPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3Express::DirectoryBucket`.
func NewCfnDirectoryBucketPropsMixin_Override(c CfnDirectoryBucketPropsMixin, props *CfnDirectoryBucketMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3express.CfnDirectoryBucketPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDirectoryBucketPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDirectoryBucketPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_s3express.CfnDirectoryBucketPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDirectoryBucketPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_s3express.CfnDirectoryBucketPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDirectoryBucketPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDirectoryBucketPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

