package interfaces


// Represents the environment a given resource lives in.
//
// Used as the return value for the `IEnvironmentAware.env` property.
//
// Example:
//   import cloudfrontMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   // Create CloudFront distribution
//   var origin IBucket
//
//   distribution := cloudfront.NewDistribution(scope, jsii.String("Distribution"), &DistributionProps{
//   	DefaultBehavior: &BehaviorOptions{
//   		Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
//   	},
//   })
//
//   // Create destination bucket
//   destBucket := s3.NewBucket(scope, jsii.String("DeliveryBucket"))
//   env := destBucket.env
//   // Add permissions to bucket to facilitate log delivery
//   bucketPolicy := s3.NewBucketPolicy(scope, jsii.String("DeliveryBucketPolicy"), &BucketPolicyProps{
//   	Bucket: destBucket,
//   	Document: iam.NewPolicyDocument(&PolicyDocumentProps{
//   		Statements: &[]PolicyStatement{
//   			iam.NewPolicyStatement(&PolicyStatementProps{
//   				Effect: iam.Effect_ALLOW,
//   				Principals: &[]IPrincipal{
//   					iam.NewServicePrincipal(jsii.String("delivery.logs.amazonaws.com")),
//   				},
//   				Actions: &[]*string{
//   					jsii.String("s3:PutObject"),
//   				},
//   				Resources: &[]*string{
//   					fmt.Sprintf("%v/AWSLogs/%v/*", destBucket.bucketArn, env.Account),
//   				},
//   				Conditions: map[string]interface{}{
//   					"StringEquals": map[string]interface{}{
//   						"s3:x-amz-acl": jsii.String("bucket-owner-full-control"),
//   						"aws:SourceAccount": env.*Account,
//   					},
//   					"ArnLike": map[string]*string{
//   						"aws:SourceArn": fmt.Sprintf("arn:aws:logs:%v:%v:delivery-source:*", env.region, env.*Account),
//   					},
//   				},
//   			}),
//   		},
//   	}),
//   })
//   // Create S3 delivery destination for logs
//   destination := logs.NewCfnDeliveryDestination(scope, jsii.String("Destination"), &CfnDeliveryDestinationProps{
//   	DestinationResourceArn: destBucket.bucketArn,
//   	Name: jsii.String("unique-destination-name"),
//   	DeliveryDestinationType: jsii.String("S3"),
//   })
//
//   distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToDestination(destination))
//
type ResourceEnvironment struct {
	// The AWS Account ID that this resource belongs to.
	//
	// Since this can be a Token (for example, when the account is
	// CloudFormation's `AWS::AccountId` intrinsic), make sure to use
	// `Token.compareStrings()` instead of comparing the values with direct
	// string equality.
	Account *string `field:"required" json:"account" yaml:"account"`
	// The AWS Region that this resource belongs to.
	//
	// Since this can be a Token (for example, when the region is CloudFormation's
	// `AWS::Region` intrinsic), make sure to use `Token.compareStrings()` instead
	// of comparing the values with direct string equality.
	Region *string `field:"required" json:"region" yaml:"region"`
}

