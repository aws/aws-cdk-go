# CDK Mixins

> **Note**: The core Mixins mechanism is now GA and available in `constructs` and `aws-cdk-lib` (`Mixins`, `Mixin`, `IMixin`, `MixinApplicator`, `ConstructSelector`).
> All service Mixins are now available in `aws-cdk-lib`.
> Please update your imports.
>
> This package continues to provide **Logs Delivery Mixins** and **EventBridge Event Facades**, which are still experimental.

<!--BEGIN STABILITY BANNER-->---


![cdk-constructs: Experimental](https://img.shields.io/badge/cdk--constructs-experimental-important.svg?style=for-the-badge)

> The APIs of higher level constructs in this module are experimental and under active development.
> They are subject to non-backward compatible changes or removal in any future version. These are
> not subject to the [Semantic Versioning](https://semver.org/) model and breaking changes will be
> announced in the release notes. This means that while you may use them, you may need to update
> your source code when upgrading to a newer version of this package.

---
<!--END STABILITY BANNER-->

CDK Mixins provide a new, advanced way to add functionality through composable abstractions.
Unlike traditional L2 constructs that bundle all features together, Mixins allow you to pick and choose exactly the capabilities you need for constructs.
Mixins can be applied during or after construct construction.
Mixins are an *addition*, *not* a replacement for construct properties.
By itself, it cannot change optionality of properties or defaults.

## Usage and documentation

See the [documentation for CDK Mixins](https://docs.aws.amazon.com/cdk/api/v2/docs/aws-cdk-lib-readme.html#mixins) in `aws-cdk-lib`.

### Built-in Mixins

### Logs Delivery

Vended Logs can delivery to 3 main destinations, a CloudWatch Log Group, an S3 bucket, and a Firehose Delivery Stream. Some resources (mostly Bedrock Agentcore resources) can deliver to a fourth destination, XRay Traces. Setting up Vended Logs delivery to each of these destinations, looks largely the same, you set up the resource which will be the source of the logs, you set up the resource which will be where the logs are delivered to, and you invoke the Mixin to perform the connection.

Configures Vended Logs for a CloudWatch Log Group destination:

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"

// Create CloudFront distribution (source resource)
var origin IBucket

distribution := cloudfront.NewDistribution(scope, jsii.String("Distribution"), &DistributionProps{
	DefaultBehavior: &BehaviorOptions{
		Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
	},
})

// Create log destination
logGroup := logs.NewLogGroup(scope, jsii.String("DeliveryLogGroup"))

// Configure log delivery using the mixin
distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToLogGroup(logGroup, &CfnDistributionConnectionLogsLogGroupProps{
	OutputFormat: cloudfrontMixins.CfnDistributionConnectionLogsOutputFormat.LogGroup_JSON,
	RecordFields: &[]CfnDistributionConnectionLogsRecordFields{
		cloudfrontMixins.CfnDistributionConnectionLogsRecordFields_CONNECTIONSTATUS,
		cloudfrontMixins.CfnDistributionConnectionLogsRecordFields_CLIENTIP,
		cloudfrontMixins.CfnDistributionConnectionLogsRecordFields_SERVERIP,
		cloudfrontMixins.CfnDistributionConnectionLogsRecordFields_TLSPROTOCOL,
	},
}))
```

Configures Vended Logs for encrypted and unencrypted S3 Bucket destinations
For encrypted S3 buckets, if the key is imported/referenced (EX: `kms.Key.fromKeyArn()`), the Mixin cannot update the key policy. Permissions for log delivery must be added manually.

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import "github.com/aws/aws-cdk-go/awscdk"


eventBus := events.NewEventBus(scope, jsii.String("EventBus"), &EventBusProps{
	EventBusName: jsii.String("my-event-bus"),
	LogConfig: &LogConfig{
		IncludeDetail: events.IncludeDetail_NONE,
		Level: events.Level_ERROR,
	},
})

logsBucket := s3.NewBucket(scope, jsii.String("Bucket"))

eventBus.With(eventBusMixins.CfnEventBusLogsMixin_INFO_LOGS().ToS3(logsBucket))

// can also set up log delivery ot encrypted buckets
key := kms.NewKey(scope, jsii.String("EncryptionKey"), &KeyProps{
	Enabled: jsii.Boolean(true),
})

encryptedBucket := s3.NewBucket(scope, jsii.String("EncryptedBucket"), &BucketProps{
	EncryptionKey: key,
})

// if no key is provided, the Mixin will attempt to find it using EncryptedResources.of()
eventBus.With(eventBusMixins.CfnEventBusLogsMixin_ERROR_LOGS().ToS3(encryptedBucket, &CfnEventBusErrorLogsS3Props{
	EncryptionKey: key,
}))
```

Configures Vended Logs for a Firehose Delivery Stream destination:

```go
import eventBusMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import "github.com/aws/aws-cdk-go/awscdk"
import firehose "github.com/aws/aws-cdk-go/awscdk"
import cdk "github.com/aws/aws-cdk-go/awscdk"


eventBus := events.NewEventBus(scope, jsii.String("EventBus"), &EventBusProps{
	EventBusName: jsii.String("my-event-bus"),
	LogConfig: &LogConfig{
		IncludeDetail: events.IncludeDetail_NONE,
		Level: events.Level_TRACE,
	},
})

firehoseBucket := s3.NewBucket(scope, jsii.String("FirehoseBucket"), &BucketProps{
	RemovalPolicy: cdk.RemovalPolicy_DESTROY,
	AutoDeleteObjects: jsii.Boolean(true),
	Encryption: s3.BucketEncryption_S3_MANAGED,
})

deliveryStream := firehose.NewCfnDeliveryStream(scope, jsii.String("DeliveryStream"), &CfnDeliveryStreamProps{
	S3DestinationConfiguration: &S3DestinationConfigurationProperty{
		BucketArn: firehoseBucket.bucketArn,
		BufferingHints: &BufferingHintsProperty{
			IntervalInSeconds: jsii.Number(10),
			SizeInMBs: jsii.Number(1),
		},
		RoleArn: iam.NewRole(scope, jsii.String("FirehoseRole"), &RoleProps{
			AssumedBy: iam.NewServicePrincipal(jsii.String("firehose.amazonaws.com")),
			InlinePolicies: map[string]PolicyDocument{
				"s3": iam.NewPolicyDocument(&PolicyDocumentProps{
					Statements: &[]PolicyStatement{
						iam.NewPolicyStatement(&PolicyStatementProps{
							Actions: &[]*string{
								jsii.String("s3:PutObject"),
							},
							Resources: &[]*string{
								firehoseBucket.ArnForObjects(jsii.String("*")),
							},
						}),
					},
				}),
			},
		}).roleArn,
	},
	DeliveryStreamEncryptionConfigurationInput: &DeliveryStreamEncryptionConfigurationInputProperty{
		KeyType: jsii.String("AWS_OWNED_CMK"),
	},
})

eventBus.With(eventBusMixins.CfnEventBusLogsMixin_ERROR_LOGS().ToFirehose(deliveryStream))
```

Configures Vended Logs for XRay Traces (unlike the other destinations, XRay Traces do not have a resource assoicated with them):

```go
import memoryMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import agentcore "github.com/aws/aws-cdk-go/awscdk"


memory := agentcore.NewCfnMemory(scope, jsii.String("Memory"), &CfnMemoryProps{
	Name: jsii.String("agentcore_memory"),
	EventExpiryDuration: jsii.Number(7),
})

memory.With(memoryMixins.CfnMemoryLogsMixin_TRACES().ToXRay())
```

When using the above methods to set up a Vended Logs configuration, the `CfnDeliveryDestination` resource is created for you as a part of the Mixin. However, there may be cases when you want to define the `CfnDeliveryDestination` resource and have the Mixin set up the rest of the connection. For those cases, use `toDestination()` when working with the Mixin.

Configures vended logs delivery for supported resources when a pre-created destination is provided:

```go
import cloudfrontMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"

// Create CloudFront distribution
var origin IBucket

distribution := cloudfront.NewDistribution(scope, jsii.String("Distribution"), &DistributionProps{
	DefaultBehavior: &BehaviorOptions{
		Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
	},
})

// Create destination bucket
destBucket := s3.NewBucket(scope, jsii.String("DeliveryBucket"))
env := destBucket.env
// Add permissions to bucket to facilitate log delivery
bucketPolicy := s3.NewBucketPolicy(scope, jsii.String("DeliveryBucketPolicy"), &BucketPolicyProps{
	Bucket: destBucket,
	Document: iam.NewPolicyDocument(&PolicyDocumentProps{
		Statements: &[]PolicyStatement{
			iam.NewPolicyStatement(&PolicyStatementProps{
				Effect: iam.Effect_ALLOW,
				Principals: &[]IPrincipal{
					iam.NewServicePrincipal(jsii.String("delivery.logs.amazonaws.com")),
				},
				Actions: &[]*string{
					jsii.String("s3:PutObject"),
				},
				Resources: &[]*string{
					fmt.Sprintf("%v/AWSLogs/%v/*", destBucket.bucketArn, env.Account),
				},
				Conditions: map[string]interface{}{
					"StringEquals": map[string]interface{}{
						"s3:x-amz-acl": jsii.String("bucket-owner-full-control"),
						"aws:SourceAccount": env.*Account,
					},
					"ArnLike": map[string]*string{
						"aws:SourceArn": fmt.Sprintf("arn:aws:logs:%v:%v:delivery-source:*", env.region, env.*Account),
					},
				},
			}),
		},
	}),
})
// Create S3 delivery destination for logs
destination := logs.NewCfnDeliveryDestination(scope, jsii.String("Destination"), &CfnDeliveryDestinationProps{
	DestinationResourceArn: destBucket.bucketArn,
	Name: jsii.String("unique-destination-name"),
	DeliveryDestinationType: jsii.String("S3"),
})

distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToDestination(destination))
```

Configures Vended Logs delivery cross account using `toDestination` (only supported for S3 and Firehose destinations):

```go
import "github.com/aws/aws-cdk-go/awscdk"
import logDestinations "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import cloudfrontMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"

var origin IBucket


destinationAccount := "123456789012"
sourceAccount := "234567890123"
region := "us-east-1"

type destinationStack struct {
	Stack
}

func newDestinationStack(scope Construct, id *string, props StackProps) *destinationStack {
	this := &destinationStack{}
	cdk.NewStack_Override(this, scope, id, props)
	// Create destination bucket
	destBucket := s3.NewBucket(this, jsii.String("DeliveryBucket"))
	logDestinations.NewS3DeliveryDestination(this, jsii.String("Destination"), &S3DeliveryDestinationProps{
		Bucket: destBucket,
		SourceAccountId: sourceAccount,
	})
	return this
}

type sourceStack struct {
	Stack
}

func newSourceStack(scope Construct, id *string, props StackProps) *sourceStack {
	this := &sourceStack{}
	cdk.NewStack_Override(this, scope, id, props)
	// Create CloudFront distribution
	distribution := cloudfront.NewDistribution(this, jsii.String("Distribution"), &DistributionProps{
		DefaultBehavior: &BehaviorOptions{
			Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
		},
	})

	destination := logs.CfnDeliveryDestination_FromDeliveryDestinationArn(this, jsii.String("Destination"), fmt.Sprintf("arn:aws:logs:%v:%v:delivery-destination:<name of delivery destination>", region, destinationAccount))

	distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToDestination(destination))
	return this
}

app := awscdk.NewApp()

destStack := newDestinationStack(app, jsii.String("destination-stack"), &StackProps{
	Env: &Environment{
		Account: destinationAccount,
		Region: jsii.String(*Region),
	},
})

sourceStack := newSourceStack(app, jsii.String("source-stack"), &StackProps{
	Env: &Environment{
		Account: sourceAccount,
		Region: jsii.String(*Region),
	},
})
```

---


## EventBridge Event Patterns

CDK Mixins automatically generates typed EventBridge event patterns for AWS resources. These patterns come in two flavors: **resource-specific** and **standalone**.

### Resource-Specific Event Patterns

Resource-specific patterns are created by attaching a resource reference (e.g. an S3 bucket). The resource identifier is automatically injected into the event pattern, so calling a pattern method with no arguments still filters events to that specific resource. For example, an S3 `objectCreatedPattern()` will automatically include the bucket name in the pattern, meaning it only matches events from that particular bucket.

#### Event Patterns Basic Usage

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import "github.com/aws/aws-cdk-go/awscdk"
import targets "github.com/aws/aws-cdk-go/awscdk"
var fn Function


// Works with L2 constructs
myBucket := s3.NewBucket(scope, jsii.String("Bucket"))
bucketEvents := awscdkmixinspreview.BucketEvents_FromBucket(myBucket)

events.NewRule(scope, jsii.String("Rule"), &RuleProps{
	EventPattern: bucketEvents.ObjectCreatedPattern(&ObjectCreatedProps{
		Object: &ObjectType{
			Key: events.Match_Wildcard(jsii.String("uploads/*")),
		},
	}),
	Targets: &[]IRuleTarget{
		targets.NewLambdaFunction(fn),
	},
})

// Also works with L1 constructs
cfnBucket := s3.NewCfnBucket(scope, jsii.String("CfnBucket"))
cfnBucketEvents := awscdkmixinspreview.BucketEvents_FromBucket(cfnBucket)

events.NewCfnRule(scope, jsii.String("CfnRule"), &CfnRuleProps{
	State: jsii.String("ENABLED"),
	EventPattern: cfnBucketEvents.*ObjectCreatedPattern(&ObjectCreatedProps{
		Object: &ObjectType{
			Key: events.Match_*Wildcard(jsii.String("uploads/*")),
		},
	}),
	Targets: &[]interface{}{
		&TargetProperty{
			Arn: fn.functionArn,
			Id: jsii.String("L1"),
		},
	},
})
```

#### Event Pattern Features

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"


bucketEvents := awscdkmixinspreview.BucketEvents_FromBucket(bucket)

// Bucket name is automatically injected from the bucket reference
pattern := bucketEvents.ObjectCreatedPattern()
```

**Event Metadata Support**: Control EventBridge pattern metadata

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import events "github.com/aws/aws-cdk-go/awscdk"


bucketEvents := awscdkmixinspreview.BucketEvents_FromBucket(bucket)

pattern := bucketEvents.ObjectCreatedPattern(&ObjectCreatedProps{
	EventMetadata: &AWSEventMetadataProps{
		Region: events.Match_Prefix(jsii.String("us-")),
		Version: &[]*string{
			jsii.String("0"),
		},
	},
})
```

### Standalone Event Patterns

Standalone patterns are not tied to any specific resource. They match events across all resources of that type. For example, a standalone `AWSAPICallViaCloudTrail.eventPattern()` will match CloudTrail API calls for all S3 buckets in the account, not just a specific one.

#### Event Patterns Basic Usage

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import "github.com/aws/aws-cdk-go/awscdk"
import targets "github.com/aws/aws-cdk-go/awscdk"

var fn Function


// Works with L2 Rule
events.NewRule(scope, jsii.String("Rule"), &RuleProps{
	EventPattern: awscdkmixinspreview.AWSAPICallViaCloudTrail_EventPattern(&AWSAPICallViaCloudTrailProps{
		TlsDetails: &TlsDetails{
			TlsVersion: &[]*string{
				jsii.String("TLSv1.3"),
			},
		},
		EventMetadata: &AWSEventMetadataProps{
			Region: &[]*string{
				jsii.String("us-east-1"),
			},
		},
	}),
	Targets: &[]IRuleTarget{
		targets.NewLambdaFunction(fn),
	},
})

// Also works with L1 CfnRule
events.NewCfnRule(scope, jsii.String("CfnRule"), &CfnRuleProps{
	State: jsii.String("ENABLED"),
	EventPattern: awscdkmixinspreview.AWSAPICallViaCloudTrail_*EventPattern(&AWSAPICallViaCloudTrailProps{
		TlsDetails: &TlsDetails{
			TlsVersion: &[]*string{
				jsii.String("TLSv1.3"),
			},
		},
		EventMetadata: &AWSEventMetadataProps{
			Region: &[]*string{
				jsii.String("us-east-1"),
			},
		},
	}),
	Targets: &[]interface{}{
		&TargetProperty{
			Arn: fn.functionArn,
			Id: jsii.String("L1"),
		},
	},
})
```

#### Event Pattern Features

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"


// Matches CloudTrail API calls across ALL S3 buckets
pattern := awscdkmixinspreview.AWSAPICallViaCloudTrail_EventPattern()
```

**Event Metadata Support**: Control EventBridge pattern metadata

```go
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
import events "github.com/aws/aws-cdk-go/awscdk"


pattern := awscdkmixinspreview.AWSAPICallViaCloudTrail_EventPattern(&AWSAPICallViaCloudTrailProps{
	EventMetadata: &AWSEventMetadataProps{
		Region: events.Match_Prefix(jsii.String("us-")),
		Version: &[]*string{
			jsii.String("0"),
		},
	},
})
```

### Available Events

Event patterns are generated for EventBridge events available in the AWS Event Schema Registry. Common examples:

**S3 Events**:

* `ObjectCreated.eventPattern()` - Object creation events
* `ObjectDeleted.eventPattern()` - Object deletion events
* `ObjectTagsAdded.eventPattern()` - Object tagging events
* `AWSAPICallViaCloudTrail.eventPattern()` - CloudTrail API calls

Import events from service-specific modules:

```go
// Resource-specific (filters to a specific bucket)
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"

// Standalone (matches across all buckets)
import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
```
